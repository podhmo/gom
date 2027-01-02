package gomdirective

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/syntax"
)

var gomiOnlyDirective = map[string]bool{
	"noescape":       true,
	"result-notaint": true,
	"mutable":        true,
	"abstract":       true,
	"private":        true,
	"role-method":    true,
}

var gomOnlyDirective = map[string]bool{
	"allow": true,
	"embed": true,
}

type gomDirectiveTarget struct {
	kind   string
	name   string
	method bool
	anchor int
}

// Validate checks the placement and payloads of known `//gom:`
// directives after a clean parse. ScanGomDirectives is deliberately
// lexical so malformed metadata never affects parsing; this pass is the
// shared metadata diagnostic oracle used by compilation and interface
// regeneration. It only reports diagnostics: callers decide whether a
// broken line is ignored, preserved, or rejected.
func Validate(src []byte, path string, interfaceFile bool, f *syntax.File) diag.List {
	var out diag.List
	attached := attachedGomDirectiveTargets(src, f)
	li := diag.NewLineIndex(src)
	directives := diag.ScanGomDirectives(src, path)
	retiredSet := map[string]bool{}
	for _, gd := range directives {
		head := effectiveGomDirectiveHead(gd)
		if head == "abstract" || head == "private" {
			retiredSet[head] = true
		}
	}
	retiredHeads := make([]string, 0, len(retiredSet))
	for head := range retiredSet {
		retiredHeads = append(retiredHeads, head)
	}
	slices.Sort(retiredHeads)
	retiredWarned := false
	for _, gd := range directives {
		head := effectiveGomDirectiveHead(gd)
		if !diag.KnownGomDirectiveHead(head) {
			continue // unknown heads are W0004's domain
		}
		fileKind := ".gom"
		if interfaceFile {
			fileKind = ".gomi"
		}
		if gomiOnlyDirective[head] && !interfaceFile {
			out.Add(diag.Warning("W0009",
				fmt.Sprintf("`//gom:%s` is a .gomi interface directive; it has no effect in a .gom source", head)).
				At(gd.Span).
				Set("directive", head).
				Set("file_kind", fileKind))
			continue
		}
		if gomOnlyDirective[head] && interfaceFile {
			out.Add(diag.Warning("W0009",
				fmt.Sprintf("`//gom:%s` is a .gom source directive; it has no effect in a .gomi interface", head)).
				At(gd.Span).
				Set("directive", head).
				Set("file_kind", fileKind))
			continue
		}
		if head == "slice-nonmutating" {
			out.Add(diag.Warning("W0009",
				"`//gom:slice-nonmutating` is a Go shim directive; it has no effect in Gom source").
				At(gd.Span).
				Set("directive", head).
				Set("file_kind", fileKind))
			continue
		}
		if head == "abstract" || head == "private" {
			if !retiredWarned {
				retiredWarned = true
				out.Add(diag.Warning("W0013",
					"retired `//gom:abstract` / `//gom:private` directives have no effect; positive-only interface regeneration drops them").
					At(gd.Span).
					Set("directive", head).
					Set("directives", retiredHeads).
					Set("replacement", "bare abstract `type T` declarations and positive-only absence"))
			}
			continue
		}

		targetLine := li.Pos(gd.Span.Start).Line
		target, hasTarget := attached[targetLine]
		switch head {
		case "embed":
			if !hasTarget {
				out.Add(detachedGomDirective(gd, head))
			} else if target.kind != "let" {
				out.Add(wrongGomDirectiveTarget(gd, head, target))
			}
		case "noescape", "result-notaint":
			rest, _ := gomDirectivePayload(gd, head)
			fields := strings.Fields(rest)
			if malformedIndexedDirective(fields) {
				out.Add(diag.Warning("W0010",
					fmt.Sprintf("malformed `//gom:%s` payload: expected `<name> <index>...` with non-negative decimal indices", head)).
					At(gd.Span).
					Set("directive", head))
				continue
			}
			if !hasTarget {
				out.Add(detachedGomDirective(gd, head))
				continue
			}
			if target.kind != "fn" && target.kind != "let" {
				out.Add(wrongGomDirectiveTarget(gd, head, target))
				continue
			}
			if fields[0] != target.name {
				out.Add(diag.Warning("W0010",
					fmt.Sprintf("`//gom:%s` guard %q does not match declaration %q", head, fields[0], target.name)).
					At(gd.Span).
					Set("directive", head).
					Set("guard", fields[0]).
					Set("target", target.name))
			}
		case "mutable":
			rest, _ := gomDirectivePayload(gd, head)
			fields := strings.Fields(rest)
			if len(fields) != 1 {
				out.Add(diag.Warning("W0010",
					fmt.Sprintf("malformed `//gom:%s` payload: expected `<type-name>`", head)).
					At(gd.Span).
					Set("directive", head))
				continue
			}
			if !hasTarget {
				out.Add(detachedGomDirective(gd, head))
				continue
			}
			if target.kind != "type" {
				out.Add(wrongGomDirectiveTarget(gd, head, target))
				continue
			}
			if fields[0] != target.name {
				out.Add(diag.Warning("W0010",
					fmt.Sprintf("`//gom:%s` guard %q does not match declaration %q", head, fields[0], target.name)).
					At(gd.Span).
					Set("directive", head).
					Set("guard", fields[0]).
					Set("target", target.name))
			}
		case "role-method":
			rest, _ := gomDirectivePayload(gd, head)
			fields := strings.Fields(rest)
			if len(fields) == 0 {
				out.Add(diag.Warning("W0011",
					"`//gom:role-method` needs the target Gom function name").
					At(gd.Span).
					Set("directive", head))
				continue
			}
			if !hasTarget {
				out.Add(detachedGomDirective(gd, head))
				continue
			}
			if target.kind != "fn" || !target.method {
				out.Add(diag.Warning("W0011",
					"`//gom:role-method` applies only to an `@method` declaration").
					At(gd.Span).
					Set("directive", head).
					Set("target_kind", target.kind))
				continue
			}
			if fields[0] != target.name {
				out.Add(diag.Warning("W0011",
					fmt.Sprintf("`//gom:role-method` guard %q does not match @method function %q", fields[0], target.name)).
					At(gd.Span).
					Set("directive", head).
					Set("guard", fields[0]).
					Set("target", target.name))
			}
		}
	}
	return out
}

func malformedIndexedDirective(fields []string) bool {
	if len(fields) < 2 {
		return true
	}
	for _, field := range fields[1:] {
		i, err := strconv.Atoi(field)
		if err != nil || i < 0 {
			return true
		}
	}
	return false
}

func detachedGomDirective(gd diag.GomDirective, head string) diag.Diagnostic {
	return diag.Warning("W0009",
		fmt.Sprintf("`//gom:%s` is detached from the declaration it describes", head)).
		At(gd.Span).
		Set("directive", head)
}

func wrongGomDirectiveTarget(gd diag.GomDirective, head string, target gomDirectiveTarget) diag.Diagnostic {
	return diag.Warning("W0009",
		fmt.Sprintf("`//gom:%s` does not apply to a %s declaration", head, target.kind)).
		At(gd.Span).
		Set("directive", head).
		Set("target_kind", target.kind)
}

func effectiveGomDirectiveHead(gd diag.GomDirective) string {
	if diag.KnownGomDirectiveHead(gd.Head) {
		return gd.Head
	}
	if diag.IsGomEmbedDirectiveText("gom:" + gd.Head) {
		return "embed"
	}
	return gd.Head
}

func gomDirectivePayload(gd diag.GomDirective, head string) (rest string, glued bool) {
	body := strings.TrimSpace(strings.TrimPrefix(gd.Text, "//gom:"))
	if !strings.HasPrefix(body, head) {
		return "", false
	}
	rest = body[len(head):]
	if rest == "" {
		return "", false
	}
	if rest[0] != ' ' && rest[0] != '\t' && rest[0] != '\r' {
		return rest, true
	}
	return strings.TrimSpace(rest), false
}

func attachedGomDirectiveTargets(src []byte, f *syntax.File) map[int]gomDirectiveTarget {
	out := map[int]gomDirectiveTarget{}
	if f == nil || f.Layout == nil {
		return out
	}
	targets := gomDirectiveTargets(f)
	if len(targets) == 0 || len(f.Comments) == 0 {
		return out
	}
	li := diag.NewLineIndex(src)
	for _, target := range targets {
		anchorLine, _ := f.Layout.LineCol(target.anchor)
		want := anchorLine - 1
		for i := len(f.Comments) - 1; i >= 0; i-- {
			c := f.Comments[i]
			if c.Sp.Start >= target.anchor {
				continue
			}
			startLine, _ := f.Layout.LineCol(c.Sp.Start)
			endOff := c.Sp.End - 1
			if endOff < c.Sp.Start {
				endOff = c.Sp.Start
			}
			endLine, _ := f.Layout.LineCol(endOff)
			if endLine != want {
				break
			}
			lineStart, _ := li.LineBounds(startLine)
			if strings.TrimSpace(string(src[lineStart:min(c.Sp.Start, len(src))])) != "" {
				break
			}
			if c.Kind == syntax.CommentBlock {
				break
			}
			if c.Kind == syntax.CommentLine && strings.HasPrefix(strings.TrimSpace(c.Text), "gom:") {
				out[startLine] = target
			}
			want = startLine - 1
		}
	}
	return out
}

func gomDirectiveTargets(f *syntax.File) []gomDirectiveTarget {
	var out []gomDirectiveTarget
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *syntax.FnDecl:
			anchor := d.Sp.Start
			if !d.AttrSp.IsZero() {
				anchor = d.AttrSp.Start
			}
			name := ""
			if d.Name != nil {
				name = d.Name.Name
			}
			out = append(out, gomDirectiveTarget{kind: "fn", name: name, method: d.Method, anchor: anchor})
		case *syntax.LetDecl:
			anchor := d.Sp.Start
			if !d.AttrSp.IsZero() {
				anchor = d.AttrSp.Start
			}
			name := ""
			if pat, ok := d.Pat.(*syntax.VarPat); ok && pat.Name != nil {
				name = pat.Name.Name
			}
			out = append(out, gomDirectiveTarget{kind: "let", name: name, anchor: anchor})
		case *syntax.TypeDecl:
			name := ""
			if d.Name != nil {
				name = d.Name.Name
			}
			out = append(out, gomDirectiveTarget{kind: "type", name: name, anchor: d.Sp.Start})
		case *syntax.ImportDecl:
			out = append(out, gomDirectiveTarget{kind: "import", anchor: d.Sp.Start})
		case *syntax.ExternDecl:
			out = append(out, gomDirectiveTarget{kind: "extern", anchor: d.Sp.Start})
		case *syntax.TestDecl:
			out = append(out, gomDirectiveTarget{kind: "test", anchor: d.Sp.Start})
		default:
			panic("unreachable")
		}
	}
	return out
}
