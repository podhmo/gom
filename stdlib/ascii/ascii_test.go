package ascii

import "testing"

func TestASCIIValues(t *testing.T) {
	t.Parallel()

	values := map[string]byte{
		"null":                      Null,
		"start_of_heading":          StartOfHeading,
		"start_of_text":             StartOfText,
		"end_of_text":               EndOfText,
		"end_of_transmission":       EndOfTransmission,
		"enquiry":                   Enquiry,
		"acknowledge":               Acknowledge,
		"bell":                      Bell,
		"backspace":                 Backspace,
		"horizontal_tab":            HorizontalTab,
		"line_feed":                 LineFeed,
		"vertical_tab":              VerticalTab,
		"form_feed":                 FormFeed,
		"carriage_return":           CarriageReturn,
		"shift_out":                 ShiftOut,
		"shift_in":                  ShiftIn,
		"data_link_escape":          DataLinkEscape,
		"device_control_1":          DeviceControl1,
		"device_control_2":          DeviceControl2,
		"device_control_3":          DeviceControl3,
		"device_control_4":          DeviceControl4,
		"negative_acknowledge":      NegativeAcknowledge,
		"synchronous_idle":          SynchronousIdle,
		"end_of_transmission_block": EndOfTransmissionBlock,
		"cancel":                    Cancel,
		"end_of_medium":             EndOfMedium,
		"substitute":                Substitute,
		"escape":                    Escape,
		"file_separator":            FileSeparator,
		"group_separator":           GroupSeparator,
		"record_separator":          RecordSeparator,
		"unit_separator":            UnitSeparator,
		"space":                     Space,
		"delete":                    Delete,
	}
	want := map[string]byte{
		"null":                      0,
		"start_of_heading":          1,
		"start_of_text":             2,
		"end_of_text":               3,
		"end_of_transmission":       4,
		"enquiry":                   5,
		"acknowledge":               6,
		"bell":                      7,
		"backspace":                 8,
		"horizontal_tab":            9,
		"line_feed":                 10,
		"vertical_tab":              11,
		"form_feed":                 12,
		"carriage_return":           13,
		"shift_out":                 14,
		"shift_in":                  15,
		"data_link_escape":          16,
		"device_control_1":          17,
		"device_control_2":          18,
		"device_control_3":          19,
		"device_control_4":          20,
		"negative_acknowledge":      21,
		"synchronous_idle":          22,
		"end_of_transmission_block": 23,
		"cancel":                    24,
		"end_of_medium":             25,
		"substitute":                26,
		"escape":                    27,
		"file_separator":            28,
		"group_separator":           29,
		"record_separator":          30,
		"unit_separator":            31,
		"space":                     32,
		"delete":                    127,
	}
	for name, got := range values {
		if got != want[name] {
			t.Errorf("%s = %d, want %d", name, got, want[name])
		}
	}
}
