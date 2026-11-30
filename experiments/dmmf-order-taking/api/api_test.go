package api_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/podhmo/gom/stdlib/result"

	"github.com/podhmo/gom/experiments/dmmf-order-taking/api"
	"github.com/podhmo/gom/experiments/dmmf-order-taking/domain"
)

const orderJSON = `{"id":"ORD-1","customerName":"Alice","shippingZip":"100-0001","lines":[{"productCode":"W123","quantity":2},{"productCode":"G9","quantity":3}]}`

// priceOf builds a Price through the only exposed constructor.
func priceOf(cents int64) domain.Price {
	p, verr := domain.PriceFromCents(cents).Unwrap()
	if verr != nil {
		panic(verr)
	}
	return p
}

func stubService() api.Service {
	return api.Service{
		CheckProductCodeExists: func(code string) bool {
			return code == "W123" || code == "G9"
		},
		CheckAddressExists: func(zip string) result.Result[string, error] {
			return result.Ok[string, error](zip)
		},
		GetProductPrice: func(pc domain.ProductCode) domain.Price {
			if domain.ProductCodeString(pc) == "W123" {
				return priceOf(2500)
			}
			return priceOf(1200)
		},
	}
}

func mustDto(t *testing.T) api.UnvalidatedOrderDto {
	t.Helper()
	var dto api.UnvalidatedOrderDto
	if err := json.Unmarshal([]byte(orderJSON), &dto); err != nil {
		t.Fatalf("unmarshal dto: %v", err)
	}
	return dto
}

func TestDtoJsonRoundTrip(t *testing.T) {
	dto := mustDto(t)
	if dto.Id != "ORD-1" || dto.CustomerName != "Alice" || dto.ShippingZip != "100-0001" {
		t.Fatalf("dto fields: %+v", dto)
	}
	if len(dto.Lines) != 2 || dto.Lines[0].ProductCode != "W123" || dto.Lines[1].Quantity != 3 {
		t.Fatalf("dto lines: %+v", dto.Lines)
	}
	b, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("marshal dto: %v", err)
	}
	if string(b) != orderJSON {
		t.Fatalf("round trip = %s, want %s", b, orderJSON)
	}
}

func TestPlaceOrderEndToEnd(t *testing.T) {
	dto := mustDto(t)
	svc := stubService()

	res, err := svc.PlaceOrder(dto)
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}

	// billing amount: 2 * 2500 + 3 * 1200 = 8600 cents, exact integer math.
	if got := domain.BillingAmountCents(res.Order.BillingAmount); got != 8600 {
		t.Fatalf("billing amount = %d cents, want 8600", got)
	}

	if len(res.Events) != 2 {
		t.Fatalf("events = %d, want 2", len(res.Events))
	}

	// events marshal as tagged unions, not the compiler's default shape.
	b0, err := json.Marshal(api.EventToDto(res.Events[0]))
	if err != nil {
		t.Fatalf("marshal event 0: %v", err)
	}
	if want := `{"ShippableOrderPlaced":{"orderId":"ORD-1"}}`; string(b0) != want {
		t.Fatalf("event 0 = %s, want %s", b0, want)
	}
	b1, err := json.Marshal(api.EventToDto(res.Events[1]))
	if err != nil {
		t.Fatalf("marshal event 1: %v", err)
	}
	if want := `{"OrderAcknowledgmentSent":{"orderId":"ORD-1"}}`; string(b1) != want {
		t.Fatalf("event 1 = %s, want %s", b1, want)
	}
}

func TestPlaceOrderValidationError(t *testing.T) {
	dto := mustDto(t)
	svc := stubService()
	svc.CheckProductCodeExists = func(string) bool { return false }

	_, err := svc.PlaceOrder(dto)
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	var f api.Failure
	if !errors.As(err, &f) {
		t.Fatalf("error type = %T, want api.Failure", err)
	}
	v, ok := f.Cause.(domain.PlaceOrderError_Validation)
	if !ok {
		t.Fatalf("cause = %T, want PlaceOrderError_Validation", f.Cause)
	}
	if _, ok := v.Err.(domain.ValidationError_NotFound); !ok {
		t.Fatalf("validation error = %T, want ValidationError_NotFound", v.Err)
	}
}

// mul boundary: a single line whose unit_price * qty overflows Int must
// surface as a Pricing error, not a wrapped (wrong) billing amount.
func TestPlaceOrderPriceMulOverflow(t *testing.T) {
	dto := api.UnvalidatedOrderDto{
		Id:           "ORD-1",
		CustomerName: "Alice",
		ShippingZip:  "100-0001",
		Lines:        []api.UnvalidatedOrderLineDto{{ProductCode: "W123", Quantity: 2}},
	}
	svc := stubService()
	svc.GetProductPrice = func(domain.ProductCode) domain.Price {
		return priceOf(int64(1) << 62) // valid Price; 2 * 2^62 wraps int64
	}

	_, err := svc.PlaceOrder(dto)
	if err == nil {
		t.Fatal("expected pricing error, got nil")
	}
	var f api.Failure
	if !errors.As(err, &f) {
		t.Fatalf("error type = %T, want api.Failure", err)
	}
	if _, ok := f.Cause.(domain.PlaceOrderError_Pricing); !ok {
		t.Fatalf("cause = %T, want PlaceOrderError_Pricing", f.Cause)
	}
}

// add boundary: individually valid line prices whose sum overflows Int
// must surface as a Pricing error.
func TestPlaceOrderBillingAddOverflow(t *testing.T) {
	dto := api.UnvalidatedOrderDto{
		Id:           "ORD-1",
		CustomerName: "Alice",
		ShippingZip:  "100-0001",
		Lines: []api.UnvalidatedOrderLineDto{
			{ProductCode: "W123", Quantity: 1},
			{ProductCode: "G9", Quantity: 1},
		},
	}
	svc := stubService()
	svc.GetProductPrice = func(domain.ProductCode) domain.Price {
		return priceOf(int64(1) << 62) // each line = 2^62; sum wraps int64
	}

	_, err := svc.PlaceOrder(dto)
	if err == nil {
		t.Fatal("expected pricing error, got nil")
	}
	var f api.Failure
	if !errors.As(err, &f) {
		t.Fatalf("error type = %T, want api.Failure", err)
	}
	if _, ok := f.Cause.(domain.PlaceOrderError_Pricing); !ok {
		t.Fatalf("cause = %T, want PlaceOrderError_Pricing", f.Cause)
	}
}

func TestPlaceOrderPanicAdapter(t *testing.T) {
	dto := mustDto(t)
	svc := stubService()
	svc.CheckAddressExists = func(zip string) result.Result[string, error] {
		panic("address service exploded")
	}

	_, err := svc.PlaceOrder(dto)
	if err == nil {
		t.Fatal("expected panic to surface as error, got nil")
	}
	var f api.Failure
	if !errors.As(err, &f) {
		t.Fatalf("error type = %T, want api.Failure", err)
	}
	sf, ok := f.Cause.(domain.PlaceOrderError_ServiceFailure)
	if !ok {
		t.Fatalf("cause = %T, want PlaceOrderError_ServiceFailure", f.Cause)
	}
	if sf.Msg == "" {
		t.Fatal("ServiceFailure message is empty")
	}
}
