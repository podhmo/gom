package rt

import (
	"reflect"
	"strconv"
	"strings"
)

// ShapeKind identifies the structural value shape Shape carries.
// Shape is the representation-independent view shared by the generated
// runtime renderer and the compiler's evaluator oracle: evaluation may
// use its own value types, but display and structural equality have one
// implementation here.
type ShapeKind int

const (
	ShapeInvalid ShapeKind = iota
	ShapeUnit
	ShapeBool
	ShapeInt
	ShapeFloat
	ShapeChar
	ShapeString
	ShapeTuple
	ShapeList
	ShapeRecord
	ShapeVariant
	ShapeError
	ShapeOpaque
	ShapeFunc
)

// ShapeField is one named field of a record or variant shape. Name is
// empty for positional variant payload slots.
type ShapeField struct {
	Name  string
	Value *Shape
}

// Shape is the canonical structural view of a value for display and
// equality. It deliberately does not model evaluation: functions have
// only display/identity, opaque Go values keep their host object for
// reflect.DeepEqual, and TypeKey preserves the emitted-Go type identity
// a type-erased box had when the shape was built.
type Shape struct {
	Kind ShapeKind

	Bool       bool
	Int        int64
	Unsigned   bool
	Float      float64
	FloatWidth int
	Rune       rune
	String     string

	Name     string // variant constructor display name
	Identity string // variant constructor identity; Name when empty
	Fields   []ShapeField
	// Elems is the eager element storage used by compiler-side shapes.
	// Consumers must use ElemCount/Elem rather than reading Elems
	// directly: reflection-backed lists may provide elements lazily so
	// rendering does not materialize the whole sequence first.
	Elems []*Shape

	elemLen int
	elemAt  func(int) *Shape

	ErrorText string

	Opaque        any    // host object for equality when Kind is ShapeOpaque
	OpaqueText    string // pre-rendered opaque form
	OpaqueTypeKey string // nominal emitted-type identity, when known

	FuncText     string
	FuncIdentity any // pointer-like identity; compared only within ShapeFunc

	InvalidText string

	// OperandParen overrides WriteShapeOperand's automatic boundary:
	// positive forces parentheses, negative suppresses them, zero uses
	// the shape kind. Typed display recipes use this to carry a static
	// type-driven decision without reimplementing the layout.
	OperandParen int
}

// ElemCount returns the number of positional elements of a tuple or
// list shape.
func (s *Shape) ElemCount() int {
	if s == nil {
		return 0
	}
	if s.Elems != nil {
		return len(s.Elems)
	}
	return s.elemLen
}

// Elem returns positional element i of a tuple or list shape. Lazy
// reflection-backed shapes convert the element on demand; such elements
// are borrow views and must be consumed before the next Elem call on the
// same parent.
func (s *Shape) Elem(i int) *Shape {
	if s == nil {
		return nil
	}
	if s.Elems != nil {
		return s.Elems[i]
	}
	if i < 0 || i >= s.elemLen {
		panic("rt: Shape element index out of range")
	}
	if s.elemAt == nil {
		return nil
	}
	return s.elemAt(i)
}

// FormatBool renders a boolean in Gom's canonical spelling.
func FormatBool(v bool) string { return strconv.FormatBool(v) }

// FormatInt renders the width-64 bit pattern n under signedness.
func FormatInt(n int64, unsigned bool) string {
	if unsigned {
		return strconv.FormatUint(uint64(n), 10)
	}
	return strconv.FormatInt(n, 10)
}

// FormatFloat renders f at the machine width encoded in width. Width 32
// uses float32 precision; every other width uses float64 precision.
func FormatFloat(f float64, width int) string {
	if width == 32 {
		return strconv.FormatFloat(f, 'g', -1, 32)
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// RoundFloat32 returns the canonical float64 image of f narrowed to
// float32 — the value width-32 arithmetic and literals carry.
func RoundFloat32(f float64) float64 { return float64(float32(f)) }

// RoundFloat narrows f to the canonical image of width. Width 32 uses
// RoundFloat32; every other width keeps f unchanged.
func RoundFloat(width int, f float64) float64 {
	if width == 32 {
		return RoundFloat32(f)
	}
	return f
}

// WrapInt narrows n to width bits under the operand signedness and
// returns its canonical width-64 bit-pattern image. Signed narrow widths
// sign-extend; unsigned narrow widths zero-extend. Width 64 and above
// keep the bit pattern unchanged.
func WrapInt(width int, unsigned bool, n int64) int64 {
	if width >= 64 {
		return n
	}
	if unsigned {
		return int64(uint64(n) & ((uint64(1) << uint(width)) - 1))
	}
	shift := uint(64 - width)
	return (n << shift) >> shift
}

// DisplayShape renders a top-level splice value. Strings and chars use
// their unquoted scalar form at the root; nested and composite values keep
// the comparison display.
func DisplayShape(v *Shape) string {
	if v == nil {
		return "nil"
	}
	switch v.Kind {
	case ShapeString:
		return v.String
	case ShapeChar:
		return string(v.Rune)
	}
	return ShowShape(v)
}

// ShowShape renders a structural value in Gom's comparison display.
func ShowShape(v *Shape) string {
	var sb strings.Builder
	writeShape(&sb, v)
	return sb.String()
}

func writeShape(sb *strings.Builder, v *Shape) {
	if v == nil {
		sb.WriteString("nil")
		return
	}
	switch v.Kind {
	case ShapeInvalid:
		if v.InvalidText != "" {
			sb.WriteString(v.InvalidText)
		} else {
			sb.WriteString("<nil>")
		}
	case ShapeUnit:
		sb.WriteString("()")
	case ShapeBool:
		sb.WriteString(strconv.FormatBool(v.Bool))
	case ShapeInt:
		var buf [32]byte
		if v.Unsigned {
			sb.Write(strconv.AppendUint(buf[:0], uint64(v.Int), 10))
		} else {
			sb.Write(strconv.AppendInt(buf[:0], v.Int, 10))
		}
	case ShapeFloat:
		var buf [64]byte
		width := 64
		if v.FloatWidth == 32 {
			width = 32
		}
		sb.Write(strconv.AppendFloat(buf[:0], v.Float, 'g', -1, width))
	case ShapeChar:
		sb.WriteString(strconv.QuoteRune(v.Rune))
	case ShapeString:
		sb.WriteString(strconv.Quote(v.String))
	case ShapeTuple:
		sb.WriteByte('(')
		for i := 0; i < v.ElemCount(); i++ {
			if i > 0 {
				sb.WriteString(", ")
			}
			WriteShapeOperand(sb, v.Elem(i))
		}
		sb.WriteByte(')')
	case ShapeList:
		sb.WriteByte('[')
		for i := 0; i < v.ElemCount(); i++ {
			if i > 0 {
				sb.WriteString(", ")
			}
			WriteShapeOperand(sb, v.Elem(i))
		}
		sb.WriteByte(']')
	case ShapeRecord:
		sb.WriteString("{ ")
		for i, f := range v.Fields {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(f.Name)
			sb.WriteString(" = ")
			WriteShapeOperand(sb, f.Value)
		}
		sb.WriteString(" }")
	case ShapeVariant:
		if len(v.Fields) == 0 {
			sb.WriteString(v.Name)
			return
		}
		sb.WriteString(v.Name)
		for _, f := range v.Fields {
			sb.WriteByte(' ')
			if f.Name != "" {
				sb.WriteByte('~')
				sb.WriteString(f.Name)
				sb.WriteString(": ")
			}
			WriteShapeOperand(sb, f.Value)
		}
	case ShapeError:
		sb.WriteString("error(")
		sb.WriteString(strconv.Quote(v.ErrorText))
		sb.WriteByte(')')
	case ShapeOpaque:
		sb.WriteString(v.OpaqueText)
	case ShapeFunc:
		sb.WriteString(v.FuncText)
	default:
		panic("unreachable")
	}
}

// WriteShapeOperand renders v in operand position. Composite values are
// parenthesized so constructor and collection boundaries stay
// unambiguous; tuples and lists already carry their own brackets.
func WriteShapeOperand(sb *strings.Builder, v *Shape) {
	if v == nil {
		sb.WriteString("nil")
		return
	}
	paren := false
	switch v.Kind {
	case ShapeInvalid, ShapeUnit, ShapeBool, ShapeInt, ShapeFloat, ShapeChar, ShapeString, ShapeTuple, ShapeList:
	case ShapeRecord, ShapeVariant, ShapeError, ShapeOpaque, ShapeFunc:
		paren = true
	default:
		panic("unreachable")
	}
	if v.OperandParen > 0 {
		paren = true
	} else if v.OperandParen < 0 {
		paren = false
	}
	if paren {
		sb.WriteByte('(')
	}
	writeShape(sb, v)
	if paren {
		sb.WriteByte(')')
	}
}

// EqualShape reports structural equality over two shapes. FloatWidth
// and Unsigned are display/machine-canonicalization metadata, not type
// identity: direct numeric equality follows the numeric payload. A
// nominal type distinction erased into an opaque box can still be
// preserved through OpaqueTypeKey.
func EqualShape(a, b *Shape) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case ShapeInvalid, ShapeUnit:
		return true
	case ShapeBool:
		return a.Bool == b.Bool
	case ShapeInt:
		return a.Int == b.Int
	case ShapeFloat:
		return a.Float == b.Float
	case ShapeChar:
		return a.Rune == b.Rune
	case ShapeString:
		return a.String == b.String
	case ShapeTuple, ShapeList:
		return equalShapeSeq(a, b)
	case ShapeRecord:
		if len(a.Fields) != len(b.Fields) {
			return false
		}
		for i := range a.Fields {
			if a.Fields[i].Name != b.Fields[i].Name || !EqualShape(a.Fields[i].Value, b.Fields[i].Value) {
				return false
			}
		}
		return true
	case ShapeVariant:
		aid, bid := a.Identity, b.Identity
		if aid == "" {
			aid = a.Name
		}
		if bid == "" {
			bid = b.Name
		}
		if aid != bid || len(a.Fields) != len(b.Fields) {
			return false
		}
		for i := range a.Fields {
			if !EqualShape(a.Fields[i].Value, b.Fields[i].Value) {
				return false
			}
		}
		return true
	case ShapeError:
		return a.ErrorText == b.ErrorText
	case ShapeOpaque:
		if a.OpaqueTypeKey != "" && b.OpaqueTypeKey != "" && a.OpaqueTypeKey != b.OpaqueTypeKey {
			return false
		}
		return reflect.DeepEqual(a.Opaque, b.Opaque)
	case ShapeFunc:
		return funcIdentityEqual(a.FuncIdentity, b.FuncIdentity)
	default:
		panic("unreachable")
	}
}

func funcIdentityEqual(a, b any) (equal bool) {
	if a == nil || b == nil {
		return false
	}
	av, bv := reflect.ValueOf(a), reflect.ValueOf(b)
	if av.Type() != bv.Type() || !av.Type().Comparable() {
		return false
	}
	// A nominally comparable type can still contain interface fields whose
	// dynamic values are non-comparable; Go panics when comparing those.
	// FuncIdentity is only an identity token, so comparison failure is false.
	defer func() {
		if recover() != nil {
			equal = false
		}
	}()
	return a == b
}

func equalShapeSeq(a, b *Shape) bool {
	if a.ElemCount() != b.ElemCount() {
		return false
	}
	for i := 0; i < a.ElemCount(); i++ {
		if !EqualShape(a.Elem(i), b.Elem(i)) {
			return false
		}
	}
	return true
}
