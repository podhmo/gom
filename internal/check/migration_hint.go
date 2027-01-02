package check

import (
	"fmt"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/migration"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/syntax"
)

type stdlibMigrationHint struct {
	ap                *Apply
	spans             []diag.Span
	function          string
	excludePipeCallee bool
}

// stdlibMigrationCandidate recognizes exactly the simple positional
// application shape the finite stdlib-label migration rewrites. The
// migration metadata is the identity table — no target names or labels
// are duplicated here.
func stdlibMigrationCandidate(e *syntax.Apply, callee *resolve.Symbol) (string, migration.StdlibLabelRule, bool) {
	if callee == nil {
		return "", migration.StdlibLabelRule{}, false
	}
	name := callee.Package + "." + callee.Name
	rule, ok := migration.StdlibLabelRules[name]
	if !ok || len(e.Args) == 0 || len(e.Args) > rule.Arity {
		return "", migration.StdlibLabelRule{}, false
	}
	rewritten := false
	for i, a := range e.Args {
		if a.Label != nil || a.Spread || a.Value == nil {
			return "", migration.StdlibLabelRule{}, false
		}
		switch a.Value.(type) {
		case *syntax.Hole, *syntax.Spread:
			return "", migration.StdlibLabelRule{}, false
		case *syntax.Ident, *syntax.Lit, *syntax.StrInterp,
			*syntax.Apply, *syntax.Select, *syntax.Unary,
			*syntax.Binary, *syntax.Lambda, *syntax.If, *syntax.Match,
			*syntax.Block, *syntax.Let, *syntax.Ignore, *syntax.Try,
			*syntax.GoExpr, *syntax.For, *syntax.SelectExpr,
			*syntax.Assign, *syntax.ListLit, *syntax.TupleLit,
			*syntax.Ascribe, *syntax.RecordLit:
			// An ordinary expression occupies the positional slot.
		default:
			panic("unreachable")
		}
		if _, ok := rule.Labels[i]; ok {
			rewritten = true
		}
	}
	return name, rule, rewritten
}

// stdlibMigrationHintSpans ties the recovery note to the application
// itself or one of its top-level arguments rather than an arbitrary
// nested error span.
func stdlibMigrationHintSpans(e *syntax.Apply) []diag.Span {
	spans := []diag.Span{e.Sp}
	for _, a := range e.Args {
		spans = append(spans, a.Value.Span())
	}
	return spans
}

// addStdlibMigrationHints turns the first E0401 caused inside a
// legacy positional migration candidate into a recovery signpost. The
// syntactic candidate is recorded while the application is checked;
// whether it is a pipe callee — the one List.append shape the rewrite
// deliberately refuses — is judged on the typed tree after inference.
func (c *checker) addStdlibMigrationHints() {
	if len(c.pendingStdlibMigrationHints) == 0 {
		return
	}
	pipeCallees := PipeCalleeApplications(c.decls)
	for _, h := range c.pendingStdlibMigrationHints {
		if h.excludePipeCallee && pipeCallees[h.ap] {
			continue
		}
		for i := range c.diags {
			d := c.diags[i]
			if d.Code != "E0401" || !spanInSet(h.spans, d.Span) {
				continue
			}
			c.diags[i] = d.AddNote(fmt.Sprintf(
				"the legacy positional call to %s is missing migrated stdlib labels; run `gom fix -migration=stdlib-labels FILE|DIR...`",
				h.function)).
				Set("migration", "stdlib-labels").
				Set("function", h.function)
			break
		}
	}
}

func spanInSet(spans []diag.Span, sp diag.Span) bool {
	for _, candidate := range spans {
		if candidate == sp {
			return true
		}
	}
	return false
}
