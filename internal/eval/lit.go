package eval

import (
	"math/big"
	"strconv"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/syntax"
	"github.com/podhmo/gom/internal/types"
)

// isFloatCon reports whether t is a builtin float constructor —
// a numeric literal can never carry a file-local `type Float` or
// `type Float32` ADT, so the unqualified name check suffices here.
func isFloatCon(t types.Type) bool {
	c, ok := types.Chase(t).(*types.Con)
	return ok && c.Qual == "" && (c.Name == "Float" || c.Name == "Float32")
}

// floatBackedField reports whether a declared field type emits as
// a builtin float — unlike isFloatCon the name alone is not
// enough: a file-local `type Float = {v: Int}` shadows the builtin
// name, so the check peels the declared type through the record
// registry until it reaches a non-record constructor. The builtin
// singleton is tested by pointer identity first, so an imported
// field spelled `Float` keeps its builtin meaning even when the
// importing package declares its own `type Float`.
func (e *interp) floatBackedField(t types.Type) bool {
	for i := 0; i < 64; i++ { // bound against a pathological cycle
		if t == types.Float || t == types.Float32 {
			return true
		}
		c, ok := types.Chase(t).(*types.Con)
		if !ok {
			return false
		}
		if ri := e.recordOf(c); ri != nil && len(ri.fields) == 1 {
			t = ri.fields[0].typ
			continue
		}
		return c.Qual == "" && (c.Name == "Float" || c.Name == "Float32")
	}
	return false
}

// floatKindOf reports whether a type computes in a float machine
// type at all, and at which width: the builtin Float is (64, true),
// builtin Float32 is (32, true), a one-field declared record peels
// like codegen's defined-type
// chain, and a named Go type answers through the width oracle —
// a float32 underlying is (32, true), float64 (64, true). Anything
// else is (64, false): not a float position.
func (e *interp) floatKindOf(t types.Type) (int, bool) {
	for i := 0; i < 64; i++ { // bound against a pathological cycle
		if t == types.Float {
			return 64, true
		}
		if t == types.Float32 {
			return 32, true
		}
		c, ok := types.Chase(t).(*types.Con)
		if ok {
			if ri := e.recordOf(c); ri != nil && len(ri.fields) == 1 {
				t = ri.fields[0].typ
				continue
			}
			if c.Qual == "" && c.Name == "Float" && !e.localT["Float"] {
				return 64, true
			}
			if c.Qual == "" && c.Name == "Float32" && !e.localT["Float32"] {
				return 32, true
			}
		}
		if e.floatWidthOracle != nil {
			if w, ok := e.floatWidthOracle(types.Chase(t)); ok {
				return w, true
			}
		}
		return 64, false
	}
	return 64, false
}

// litValueTyped is litValue plus the defined-type peel: a literal
// whose checked type is a Float-backed declared type (`type Score
// = {v: Float}`) or a float-underlying named Go type must
// materialize as a float — matching codegen's `Score(1)` /
// `SmallRatio(1)` — so the stored value, the pattern-bound value,
// and the field projection all carry the same VFloat kind.
func (e *interp) litValueTyped(kind syntax.LitKind, text string, typ types.Type, sp diag.Span) Value {
	width, floaty := e.floatKindOf(typ)
	if floaty {
		typ = types.Float
	}
	v := litValue(kind, text, typ, sp)
	if i, ok := v.(*VInt); ok {
		w, unsigned := e.intOperandShape(typ)
		return &VInt{N: wrapInt(w, unsigned, i.N), U: unsigned}
	}
	// Width-canonical construction: a float literal typed at a
	// float32-width position materializes the float32 image — the
	// same rounding the emitted constant conversion applies — so
	// `16777217.0` in a SmallRatio field IS `16777216.0`, matching
	// the compiled comparison (wave45 lane B). The parse happens at
	// the width's own precision where possible: a float64 parse
	// rounded down afterward can land on the wrong side of a
	// float32 midpoint (double rounding). Spellings ParseFloat
	// rejects at 32 (base-prefixed ints) fall back to the rounded
	// 64-bit parse.
	if f, ok := v.(*VFloat); ok {
		if width == 32 {
			if f32, err := strconv.ParseFloat(text, 32); err == nil {
				return &VFloat{F: f32, W: 32}
			}
		}
		// Stamp only width 32 — zero is the float64 default, and a
		// width-64 tag would split otherwise-equal values in the
		// boxed-any DeepEqual comparison (a literal carries the tag
		// where an arithmetic result carries none).
		if width == 32 {
			return &VFloat{F: roundFloat(width, f.F), W: 32}
		}
		return &VFloat{F: f.F}
	}
	return v
}

// isInt32Con reports whether t is the builtin Int32 constructor —
// the same name-check argument as isFloatCon applies.
func isInt32Con(t types.Type) bool {
	c, ok := types.Chase(t).(*types.Con)
	return ok && c.Qual == "" && c.Name == "Int32"
}

// litValue builds the value of a literal node. Text is the source
// lexeme (see doc.go for the quoting contract); failures are
// CodeInternal diagnostics since check fixes literal meaning. typ
// is the node's checked type — an integer literal spelled `1` but
// typed Float (`let m = 1` under a Float binder, a `1` pattern
// under a Float scrutinee) is a float *value*, matching codegen's
// per-literal `float64(...)` materialization.
func litValue(kind syntax.LitKind, text string, typ types.Type, sp diag.Span) Value {
	switch kind {
	case syntax.LitUnit:
		return &VUnit{}
	case syntax.LitBool:
		switch text {
		case "true":
			return &VBool{B: true}
		case "false":
			return &VBool{B: false}
		}
		failData(CodeInternal, "invalid bool literal", sp, "text", text)
	case syntax.LitInt:
		if isFloatCon(typ) {
			// A Float-typed integer literal materializes as
			// float64(text) in generated code, which accepts
			// digits ParseInt would overflow (`let m: Float =
			// 99999999999999999999`). Parse the value the same
			// way: decimal spellings (the huge ones included)
			// go through ParseFloat; base-prefixed spellings
			// ParseFloat rejects (0x/0o/0b) go through a big
			// integer so their width is not int64-limited
			// either.
			if f, err := strconv.ParseFloat(text, 64); err == nil {
				return &VFloat{F: f}
			}
			if i, ok := new(big.Int).SetString(text, 0); ok {
				f, _ := i.Float64()
				return &VFloat{F: f}
			}
			failData(CodeInternal, "invalid int literal", sp, "text", text)
		}
		n, err := strconv.ParseInt(text, 0, 64)
		if err != nil {
			// An in-uint64-range magnitude means the spelled
			// literal is the operand of a unary `-` whose result
			// fits — `-9223372036854775808` materializes as
			// MinInt64 exactly like the emitted Go constant.
			// Wider literals are invalid programs the emitted
			// code cannot build anyway, so they keep the
			// malformed-text diagnostic.
			u, uerr := strconv.ParseUint(text, 0, 64)
			if uerr != nil {
				failData(CodeInternal, "invalid int literal", sp, "text", text)
			}
			n = int64(u)
		}
		if isInt32Con(typ) {
			// Width-aware materialization (spec 3.3): an Int32
			// literal is an int32 value — sign-extended back to
			// the VInt int64 like every Int32 operation's result.
			n = int64(int32(n))
		}
		return &VInt{N: n}
	case syntax.LitFloat:
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			failData(CodeInternal, "invalid float literal", sp, "text", text)
		}
		return &VFloat{F: f}
	case syntax.LitStr:
		return &VStr{S: unquoteString(text, sp)}
	case syntax.LitChar:
		return &VChar{R: unquoteChar(text, sp)}
	default:
		failData(CodeInternal, "unknown literal kind", sp, "kind", int(kind))
	}
	panic("unreachable")
}

// unquoteString decodes a string literal: a `"..."`-quoted lexeme is
// stripped of its quotes; a bare text is taken as-is. Gom escapes are
// decoded either way.
func unquoteString(text string, sp diag.Span) string {
	s, err := syntax.DecodeString(text)
	if err != nil {
		failData(CodeInternal, err.Error(), sp, "text", text)
	}
	return s
}

// unquoteChar decodes a char literal to its code point; a bare
// single-rune text is taken as-is.
func unquoteChar(text string, sp diag.Span) rune {
	r, err := syntax.DecodeChar(text)
	if err != nil {
		failData(CodeInternal, err.Error(), sp, "text", text)
	}
	return r
}

// unescape decodes a bare string text chunk. The decoder is shared
// with codegen so evaluator and compiled output cannot drift.
func unescape(s string, sp diag.Span) string {
	out, err := syntax.DecodeString(s)
	if err != nil {
		failData(CodeInternal, err.Error(), sp, "text", s)
	}
	return out
}
