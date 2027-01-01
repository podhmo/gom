// Package migrate carries finite, opt-in source migration rewrites.
package migrate

import (
	"fmt"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/syntax"
)

type stdlibLabelRule struct {
	arity  int
	labels map[int]string // zero-based legacy positional index -> migrated label
}

var stdlibLabelRules = map[string]stdlibLabelRule{
	"github.com/podhmo/gom/stdlib/str.slice": {
		arity: 3, labels: map[int]string{1: "hi"},
	},
	"github.com/podhmo/gom/stdlib/list.range": {
		arity: 2, labels: map[int]string{1: "hi"},
	},
	"github.com/podhmo/gom/stdlib/list.fold": {
		arity: 3, labels: map[int]string{1: "acc"},
	},
	"github.com/podhmo/gom/stdlib/list.append": {
		arity: 2, labels: map[int]string{0: "prefix", 1: "suffix"},
	},
	"github.com/podhmo/gom/stdlib/cmp.member": {
		arity: 3, labels: map[int]string{1: "x"},
	},
	"github.com/podhmo/gom/stdlib/cmp.pair_eq": {
		arity: 2, labels: map[int]string{1: "eb"},
	},
	"github.com/podhmo/gom/stdlib/cmp.pair_ord": {
		arity: 2, labels: map[int]string{1: "ob"},
	},
	"github.com/podhmo/gom/stdlib/cmp.result_eq": {
		arity: 2, labels: map[int]string{1: "ee"},
	},
	"github.com/podhmo/gom/stdlib/cmp.result_ord": {
		arity: 2, labels: map[int]string{1: "oe"},
	},
}

// StdlibLabelFixes derives the opt-in `gom fix -migration=stdlib-labels`
// rewrite set from typed applications. It deliberately recognizes only
// simple positional applications of the resolved stdlib symbols. Aliased
// function values, mixed already-labeled calls, spreads, holes,
// over-application, arguments continued outside a parenthesized callee,
// and pipeline uses of List.append are outside the finite rule set.
func StdlibLabelFixes(results []*build.Result, srcs map[string][]byte) diag.List {
	var out diag.List
	for _, r := range results {
		if r == nil || r.Typed == nil {
			continue
		}
		out = append(out, stdlibLabelFileFixes(r.Typed, srcs)...)
	}
	return out
}

func stdlibLabelFileFixes(f *check.File, srcs map[string][]byte) diag.List {
	grouping := map[int]int{}
	if src, ok := srcs[f.Sp.File]; ok {
		grouping = syntax.GroupingStarts(src, f.Sp.File)
	}
	pipeCallees := map[*check.Apply]bool{}
	for _, d := range f.Decls {
		check.WalkDecl(d, func(e check.Expr) {
			b, ok := e.(*check.Binary)
			if !ok {
				return
			}
			var callee check.Expr
			switch b.Op {
			case syntax.BinPipeFwd:
				callee = b.Y
			case syntax.BinPipeBack:
				callee = b.X
			default:
				return
			}
			if ap, ok := callee.(*check.Apply); ok {
				pipeCallees[ap] = true
			}
		})
	}

	var out diag.List
	for _, d := range f.Decls {
		check.WalkDecl(d, func(e check.Expr) {
			ap, ok := e.(*check.Apply)
			if !ok {
				return
			}
			if d, ok := stdlibLabelApplyFix(ap, pipeCallees, grouping); ok {
				out = append(out, d)
			}
		})
	}
	return out
}

func stdlibLabelApplyFix(ap *check.Apply, pipeCallees map[*check.Apply]bool, grouping map[int]int) (diag.Diagnostic, bool) {
	sym := ap.Call.Callee
	if sym == nil {
		return diag.Diagnostic{}, false
	}
	rule, ok := stdlibLabelRules[sym.Package+"."+sym.Name]
	if !ok || len(ap.Args) == 0 || len(ap.Args) > rule.arity {
		return diag.Diagnostic{}, false
	}
	if sym.Name == "append" && pipeCallees[ap] {
		return diag.Diagnostic{}, false
	}

	var edits []diag.Edit
	for i, a := range ap.Args {
		if a.Label != "" || a.Spread {
			return diag.Diagnostic{}, false
		}
		if _, hole := a.Value.(*check.Hole); hole {
			return diag.Diagnostic{}, false
		}
		label, ok := rule.labels[i]
		if !ok {
			continue
		}
		sp := a.Value.Span()
		if !sp.Valid() {
			return diag.Diagnostic{}, false
		}
		start := sp.Start
		if outer, ok := grouping[start]; ok {
			start = outer
		}
		edits = append(edits, diag.Edit{
			Span: diag.Span{File: sp.File, Start: start, End: start},
			Text: "~" + label + ": ",
		})
	}
	if len(edits) == 0 {
		return diag.Diagnostic{}, false
	}
	name := sym.Package + "." + sym.Name
	d := diag.Warning("W0012",
		fmt.Sprintf("the legacy positional call to %s can use the migrated stdlib labels", name)).
		At(ap.Span()).
		Set("migration", "stdlib-labels").
		Set("function", name).
		AddFix(diag.Fix{
			Title:         "add migrated stdlib argument labels",
			Applicability: diag.ApplicabilitySafe,
			Edits:         edits,
		})
	return d, true
}
