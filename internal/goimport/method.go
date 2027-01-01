package goimport

// Method lookup for `x.M` on Go-typed receivers — the optional
// check.MethodSource (docs/decisions/2026-11-03-go-types-mapping.md
// "Methods"). The resolver cannot enumerate a named type's method set
// from package members, so the checker asks here when a selector on a
// types.Go (or Ptr-of-types.Go) receiver resolved to no ordinary
// member. Found methods mint KindMethod symbols registered in the
// same per-symbol table, so SignatureOf/GoSigOf/CallGo/member codegen
// all work through the ordinary machinery.
//
// Method sets follow the receiver's Gom type: `T` searches the value
// method set of the named type, `Ptr T` the pointer method set. As a
// fallback the `T` lookup also consults the pointer set — Go takes
// `(&x).M()` for addressable receivers, and lowering materializes a
// non-addressable receiver into an addressable temporary. A mutation
// on that temporary cannot reach the source value; the post-inference
// lint warns for the Unit-result shape (W0503, spec section 8.1).

import (
	"fmt"
	"go/types"
	"strings"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/lower"
	"github.com/podhmo/gom/internal/resolve"
	gt "github.com/podhmo/gom/internal/types"
)

// MethodOf returns the method symbol and Gom-view signature of name
// on the Go named type behind recv — the check.MethodSource entry.
// recv may be a types.Go directly or a `Ptr` to one; the builtin
// GoError type is also admitted, standing for the universe `error`
// interface.
func (l *Loader) MethodOf(recv gt.Type, name string) (*resolve.Symbol, check.Signature, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := gt.Chase(recv)
	ptr := false
	if c, ok := t.(*gt.Con); ok && c.Qual == "" && c.Name == "Ptr" && len(c.Args) == 1 {
		t = c.Args[0]
		ptr = true
	}
	t = gt.Chase(t)

	// named is the go/types named type behind the receiver and
	// path/recvName feed the interned method symbol's identity.
	var named *types.Named
	path, recvName := "", ""
	if g, ok := t.(*gt.Go); ok {
		n, found := l.named[g.Ref]
		if !found {
			return nil, check.Signature{}, false
		}
		named, path, recvName = n, g.Ref.Path, g.Ref.Name
		if len(g.Args) != 0 {
			parts := make([]string, len(g.Args))
			for i, a := range g.Args {
				parts[i] = fmt.Sprintf("%q", a.String())
			}
			recvName += "[" + strings.Join(parts, ", ") + "]"
			bt := l.boundaryTypeOf(g, true)
			inst, ok := bt.(*types.Named)
			if !ok {
				if hasUnboundMeta(g) {
					return nil, check.Signature{}, false
				}
				return l.unmappableMethodSym(path, recvName, name), check.Signature{}, true
			}
			named = inst
		}
	} else if gt.Equal(t, gt.GoError) {
		// The universe `error` interface maps to the builtin GoError
		// type rather than a types.Go handle — the one Go-typed
		// receiver l.named cannot hold. Its method set is the
		// interface's own (Error); `Ptr GoError` reaches the same
		// method through Go's implicit deref.
		if n, ok := types.Universe.Lookup("error").Type().(*types.Named); ok {
			named, recvName = n, "error"
		}
	}
	if named == nil {
		return nil, check.Signature{}, false
	}
	var sets []*types.MethodSet
	switch {
	case gt.Equal(t, gt.GoError):
		// The interface's own set — also what `pe.M` on a `*error`
		// consults through the deref rule (the pointer's method
		// set proper is empty).
		sets = []*types.MethodSet{types.NewMethodSet(named)}
	case ptr:
		sets = []*types.MethodSet{types.NewMethodSet(types.NewPointer(named))}
	default:
		// Pointer methods come second: Go resolves `x.M` on an
		// addressable x by taking &x itself.
		sets = []*types.MethodSet{
			types.NewMethodSet(named),
			types.NewMethodSet(types.NewPointer(named)),
		}
	}
	for _, ms := range sets {
		for sel := range ms.Methods() {
			sel := sel
			fn, ok := sel.Obj().(*types.Func)
			if !ok || fn.Name() != name {
				continue
			}
			sig, ok := sel.Type().(*types.Signature)
			if !ok {
				continue
			}
			return l.methodSym(path, recvName, fn, sig)
		}
	}
	return nil, check.Signature{}, false
}

// methodSym returns the KindMethod symbol for a Go method — one
// symbol per (package, receiver type, method) so every `x.M` site
// shares the callee — and registers its metadata so SignatureOf and
// GoSigOf answer it like any loaded member.
func (l *Loader) methodSym(path, recvName string, fn *types.Func, sig *types.Signature) (*resolve.Symbol, check.Signature, bool) {
	key := path + "." + recvName + "." + fn.Name()
	if sym, ok := l.msyms[key]; ok {
		return sym, l.syms[sym].ck, true
	}
	// The selection type is already receiver-free in its parameter and
	// result tuples; Recv only records where the method came from. Keep
	// the original signature rather than rebuilding it — rebuilding a
	// generic method rebinds its type parameters and panics in go/types.
	sym := &resolve.Symbol{
		Name:    fn.Name(),
		Kind:    resolve.KindMethod,
		IsGo:    true,
		Package: path,
	}
	m := &member{obj: fn, sig: sig}
	l.sigOf(sym, m, sig)
	applyNarrowFdBridge(sym, m, fn, sig)
	if recv := sig.Recv(); recv != nil {
		_, m.ck.PointerReceiver = recv.Type().(*types.Pointer)
	}
	if fn.Pkg() != nil {
		if recv := receiverTypeName(fn); recv != "" {
			sym.NonMutatingSlices = l.nonmutatingSliceParams(fn.Pkg().Path(), recv+"."+fn.Name(), sig)
		}
	}
	l.syms[sym] = m
	l.msyms[key] = sym
	// A method whose signature is unrepresentable still binds — the
	// checker's hiddenDiag reports E0501 with the reason where the
	// member expression is checked.
	return sym, m.ck, true
}

// applyNarrowFdBridge exposes exactly `(*os.File).Fd` as the narrow
// file-descriptor bridge. The raw result is Go `uintptr`, but the
// supported use is a small integer handle for fd-taking APIs, so the
// Gom view is `Int`; lowering records the raw `Go.Uintptr` type and
// emits the ordinary numeric conversion. Every other uintptr-bearing
// signature stays hidden.
func applyNarrowFdBridge(sym *resolve.Symbol, m *member, fn *types.Func, sig *types.Signature) {
	if sym.Hidden != "result 0: uintptr is not supported yet" || fn.Name() != "Fd" || fn.Pkg() == nil || fn.Pkg().Path() != "os" || receiverTypeName(fn) != "File" {
		return
	}
	if sig.Params().Len() != 0 || sig.Results().Len() != 1 {
		return
	}
	b, ok := sig.Results().At(0).Type().(*types.Basic)
	if !ok || b.Kind() != types.Uintptr {
		return
	}
	sym.Hidden = ""
	sym.HiddenCode = ""
	m.ck = check.Signature{Type: gt.Fn(gt.Int)}
	m.gs = lower.GoSig{
		Arity:    0,
		Results:  core.GoResultsOne,
		ResTypes: []gt.Type{gt.GoUintptr},
	}
}

// receiverTypeName names the defined receiver type a Go method was
// declared on. Method selection signatures are receiver-free, so the
// contract key comes from the method object's own signature.
func receiverTypeName(fn *types.Func) string {
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil {
		return ""
	}
	t := sig.Recv().Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if n, ok := t.(*types.Named); ok && n.Obj() != nil {
		return n.Obj().Name()
	}
	return ""
}

// unmappableMethodSym reports method lookup on an instantiated generic
// receiver whose type arguments cannot be reconstructed as go/types
// boundary types. Without this the checker would fall through to the
// generic "no field or method" mismatch even when the method exists; the
// honest limitation is that the receiver's method set is unavailable.
func (l *Loader) unmappableMethodSym(path, recvName, name string) *resolve.Symbol {
	key := path + "." + recvName + "." + name + ".unmappable"
	if sym, ok := l.msyms[key]; ok {
		return sym
	}
	sym := &resolve.Symbol{
		Name:    name,
		Kind:    resolve.KindMethod,
		IsGo:    true,
		Package: path,
		Hidden:  "method set is unavailable because an instantiated type argument cannot be represented at the Go boundary",
	}
	l.msyms[key] = sym
	return sym
}

// hasUnboundMeta reports whether a type still contains an unsolved
// inference meta. Method lookup then returns false so the checker can
// defer the selector instead of freezing a temporary unknown into the
// unmappable-boundary diagnostic.
func hasUnboundMeta(t gt.Type) bool {
	switch t := gt.Chase(t).(type) {
	case *gt.Meta:
		return true
	case *gt.Con:
		for _, a := range t.Args {
			if hasUnboundMeta(a) {
				return true
			}
		}
	case *gt.Func:
		for _, p := range t.Params {
			if hasUnboundMeta(p.Type) {
				return true
			}
		}
		return hasUnboundMeta(t.Ret)
	case *gt.Tuple:
		for _, e := range t.Elems {
			if hasUnboundMeta(e) {
				return true
			}
		}
	case *gt.Go:
		for _, a := range t.Args {
			if hasUnboundMeta(a) {
				return true
			}
		}
	case *gt.Var:
	default:
		panic("unreachable")
	}
	return false
}
