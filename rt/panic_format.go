package rt

import (
	"fmt"
	"reflect"
	"strconv"
	"unicode/utf8"
)

const (
	panicFormatMaxDepth  = 6
	panicFormatMaxItems  = 4
	panicFormatMaxString = 128
)

// formatPanicValue renders a compact Go-like value without trusting
// composite formatting to terminate. User-defined Error/String methods
// are tried only at the root and are isolated by panicMessage; inside a
// composite value reflection keeps traversal depth- and item-bounded.
func formatPanicValue(v reflect.Value, depth int) string {
	if depth > panicFormatMaxDepth {
		return "..."
	}
	if !v.IsValid() {
		return "nil"
	}
	for v.Kind() == reflect.Interface {
		if v.IsNil() {
			return "nil"
		}
		v = v.Elem()
	}
	t := v.Type()
	switch v.Kind() {
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32:
		return strconv.FormatFloat(v.Float(), 'g', -1, 32)
	case reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'g', -1, 64)
	case reflect.Complex64, reflect.Complex128:
		return fmt.Sprint(v.Complex())
	case reflect.String:
		return strconv.Quote(truncatePanicString(v.String()))
	case reflect.Pointer:
		if v.IsNil() {
			return t.String() + "(nil)"
		}
		return "&" + formatPanicValue(v.Elem(), depth+1)
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return t.String() + "(nil)"
		}
		out := "["
		n := v.Len()
		for i := 0; i < n && i < panicFormatMaxItems; i++ {
			if i > 0 {
				out += " "
			}
			out += formatPanicValue(v.Index(i), depth+1)
		}
		if n > panicFormatMaxItems {
			out += " ..."
		}
		return out + "]"
	case reflect.Map:
		if v.IsNil() {
			return t.String() + "(nil)"
		}
		// Do not iterate: a panic payload may be a map shared with
		// another goroutine, and concurrent map iteration/write is
		// itself fatal in Go.
		return t.String() + "(...)"
	case reflect.Struct:
		if t.Name() == "" && t.NumField() == 0 {
			return "()"
		}
		out := t.String() + "{"
		n := t.NumField()
		for i := 0; i < n && i < panicFormatMaxItems; i++ {
			if i > 0 {
				out += " "
			}
			out += t.Field(i).Name + ":" + formatPanicValue(v.Field(i), depth+1)
		}
		if n > panicFormatMaxItems {
			out += " ..."
		}
		return out + "}"
	default:
		return t.String() + "(...)"
	}
}

// truncatePanicString bounds a nested string without decoding it into
// a fresh rune slice. Slicing the original text preserves invalid
// UTF-8 bytes for strconv.Quote; converting through []rune would
// replace each one with U+FFFD and collapse distinct payloads.
func truncatePanicString(text string) string {
	if utf8.RuneCountInString(text) <= panicFormatMaxString {
		return text
	}
	pos, count := 0, 0
	for pos < len(text) {
		if count == panicFormatMaxString-3 {
			return text[:pos] + "..."
		}
		_, size := utf8.DecodeRuneInString(text[pos:])
		pos += size
		count++
	}
	return text
}

func callPanicText(fn func() string) (out string, ok bool) {
	defer func() {
		if recover() != nil {
			out = ""
			ok = false
		}
	}()
	return fn(), true
}

func panicText(p any) string {
	if s, ok := p.(string); ok {
		return s
	}
	if err, ok := p.(error); ok {
		if text, ok := callPanicText(err.Error); ok {
			return text
		}
	}
	if st, ok := p.(fmt.Stringer); ok {
		if text, ok := callPanicText(st.String); ok {
			return text
		}
	}
	return formatPanicValue(reflect.ValueOf(p), 0)
}
