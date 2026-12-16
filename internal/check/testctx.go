package check

import (
	"fmt"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/resolve"
)

// analyzeTestContexts marks the test-only helper functions whose
// generated implementation needs the caller's *testing.T. The need is
// transitive: a helper that calls — or merely captures as a value —
// a context-needing helper must itself receive the context so the
// callee/adapted closure can use it. The analysis runs after ordinary
// type checking because the checker must first allow assertions in
// test-only function bodies.
func (c *checker) analyzeTestContexts() {
	helpers := map[*resolve.Symbol]*FnDecl{}
	for _, d := range c.decls {
		fn, ok := d.(*FnDecl)
		// A generalized non-lambda let's Thunk is still a package
		// initializer, not a helper function callers can pass context to.
		if !ok || fn.Sym == nil || fn.Sym.Kind != resolve.KindFunc ||
			!fn.Sym.TestOnly || fn.Body == nil || fn.Thunk {
			continue
		}
		helpers[fn.Sym] = fn
	}
	edges := map[*resolve.Symbol]map[*resolve.Symbol]bool{}
	needs := map[*resolve.Symbol]bool{}
	for sym, fn := range helpers {
		WalkExpr(fn.Body, func(e Expr) {
			var ref *resolve.Symbol
			switch e := e.(type) {
			case *Var:
				ref = e.Sym
			case *MemberExpr:
				ref = e.Sym
			}
			if ref == nil {
				return
			}
			if ref.Kind == resolve.KindBuiltin && (ref.Name == "assert" || ref.Name == "assert_eq") {
				needs[sym] = true
			}
			if ref.Kind == resolve.KindFunc && ref.TestOnly {
				if edges[sym] == nil {
					edges[sym] = map[*resolve.Symbol]bool{}
				}
				edges[sym][ref] = true
			}
		})
	}

	for changed := true; changed; {
		changed = false
		for sym, outs := range edges {
			if needs[sym] {
				continue
			}
			for out := range outs {
				if needs[out] {
					needs[sym] = true
					changed = true
					break
				}
			}
		}
	}
	for sym := range needs {
		sym.TestContext = true
	}

	// A top-level @test let that remains an initializer — including a
	// generalized non-lambda thunk — has no generated *testing.T
	// parameter. Capturing a context-needing helper there would emit a
	// closure over a nonexistent context.
	for _, d := range c.decls {
		testFixture := false
		permittedLambdaFixture := false
		switch d := d.(type) {
		case *LetDecl:
			for _, sym := range patBoundSyms(d.Pat) {
				if sym != nil && sym.TestOnly {
					testFixture = true
					break
				}
			}
			// Only a root lambda-let received the helper assertion
			// permission while checking. If it failed to flip, direct
			// assertions in its body need E0804 here; assertions in any
			// other initializer were already rejected as ordinary E0803.
			_, permittedLambdaFixture = unascribe(d.Value).(*Lambda)
		case *FnDecl:
			// A generalized non-lambda @test let becomes a thunk: a
			// niladic function whose body is still a package-level
			// initializer value, not a helper invoked with a test
			// context. Lambda lets are different: they flip to ordinary
			// function declarations and are legitimate helpers.
			testFixture = d.Thunk && d.Sym != nil && d.Sym.TestOnly
		}
		if !testFixture {
			continue
		}
		WalkDecl(d, func(e Expr) {
			var ref *resolve.Symbol
			switch e := e.(type) {
			case *Var:
				ref = e.Sym
			case *MemberExpr:
				ref = e.Sym
			}
			if ref == nil {
				return
			}
			if permittedLambdaFixture && ref.Kind == resolve.KindBuiltin && (ref.Name == "assert" || ref.Name == "assert_eq") {
				c.diags.Add(diag.Error("E0804",
					fmt.Sprintf("`%s` needs a test context and cannot be used in a top-level test fixture initializer", ref.Name)).
					At(e.Span()).Set("helper", ref.Name))
				return
			}
			if ref.TestContext {
				c.diags.Add(diag.Error("E0804",
					fmt.Sprintf("`%s` needs a test context and cannot be referenced from a top-level test fixture initializer", ref.Name)).
					At(e.Span()).Set("helper", ref.Name))
			}
		})
	}
}
