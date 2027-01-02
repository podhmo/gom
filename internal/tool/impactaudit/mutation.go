package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/syntax"
)

type mutationSpec struct {
	Op      string
	Package string
	Name    string
}

type mutationReport struct {
	Op      string `json:"op"`
	Package string `json:"package"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
}

type mutationPlan struct {
	Mutations           []mutationReport
	InterfaceDependents map[string][]string
}

type interfaceDeclInfo struct {
	name         string
	kind         string
	sp           diag.Span
	attrSp       diag.Span
	docSp        diag.Span
	typeBody     syntax.TypeBody
	typeBodyKind string
}

type interfaceModel struct {
	ordered      []interfaceDeclInfo
	decls        map[string]interfaceDeclInfo
	patternDecls map[string]interfaceDeclInfo
	constructors map[string]bool
	recordFields map[string]bool
	typeNames    map[string]bool
	dependencies map[string]map[string]bool
}

type byteEdit struct {
	start int
	end   int
}

type mutationCandidate struct {
	spec mutationSpec
	kind string
}

func (c mutationCandidate) id() string {
	return c.spec.Op + ":" + c.spec.Package + "." + c.spec.Name
}

func mutationCandidates(src []byte, path, target string) ([]mutationCandidate, error) {
	model, err := scanInterfaceModel(src, path)
	if err != nil {
		return nil, err
	}
	var out []mutationCandidate
	for _, decl := range model.ordered {
		out = append(out, mutationCandidate{
			spec: mutationSpec{Op: "hide", Package: target, Name: decl.name},
			kind: decl.kind,
		})
		if decl.kind == "type" && (decl.typeBodyKind == "sum" || decl.typeBodyKind == "record") {
			out = append(out, mutationCandidate{
				spec: mutationSpec{Op: "abstract", Package: target, Name: decl.name},
				kind: decl.kind,
			})
		}
	}
	return out, nil
}

func parseMutationSpec(op, raw, target string) (mutationSpec, error) {
	if op != "hide" && op != "abstract" {
		return mutationSpec{}, fmt.Errorf("unknown mutation operation %q", op)
	}
	prefix := target + "."
	if !strings.HasPrefix(raw, prefix) {
		return mutationSpec{}, fmt.Errorf("%s mutation %q must use the exact target prefix %q", op, raw, prefix)
	}
	name := strings.TrimPrefix(raw, prefix)
	if name == "" || strings.Contains(name, ".") || !validMutationIdent(name) {
		return mutationSpec{}, fmt.Errorf("%s mutation %q has invalid member name %q", op, raw, name)
	}
	return mutationSpec{Op: op, Package: target, Name: name}, nil
}

func validMutationIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if r == '_' || unicode.IsLetter(r) {
			continue
		}
		if i > 0 && unicode.IsDigit(r) {
			continue
		}
		return false
	}
	return utf8.ValidString(s)
}

func generateMutatedInterface(src []byte, path, target string, specs []mutationSpec) ([]byte, mutationPlan, error) {
	if len(specs) == 0 {
		return nil, mutationPlan{}, fmt.Errorf("at least one mutation is required")
	}
	model, err := scanInterfaceModel(src, path)
	if err != nil {
		return nil, mutationPlan{}, err
	}
	seen := map[string]bool{}
	var edits []byteEdit
	plan := mutationPlan{InterfaceDependents: map[string][]string{}}
	hiddenNames := map[string]bool{}
	hiddenTypes := map[string]bool{}
	li := diag.NewLineIndex(src)
	for _, spec := range specs {
		if spec.Package != target {
			return nil, mutationPlan{}, fmt.Errorf("%s mutation %s.%s does not target %s", spec.Op, spec.Package, spec.Name, target)
		}
		if seen[spec.Name] {
			return nil, mutationPlan{}, fmt.Errorf("multiple mutations target %s in one hypothetical", spec.Name)
		}
		seen[spec.Name] = true
		d, ok := model.decls[spec.Name]
		if !ok {
			if pd, found := model.patternDecls[spec.Name]; found && pd.kind == "let" {
				return nil, mutationPlan{}, fmt.Errorf("hide %s is a multi-binding let member; hide the whole declaration manually or split it first", spec.Name)
			}
			if model.constructors[spec.Name] {
				return nil, mutationPlan{}, fmt.Errorf("hide %s is a constructor; constructors are not independent positive declarations", spec.Name)
			}
			if model.recordFields[spec.Name] {
				return nil, mutationPlan{}, fmt.Errorf("hide %s is a record field; record fields are not independent positive declarations", spec.Name)
			}
			return nil, mutationPlan{}, fmt.Errorf("%s target %s.%s is not a public interface declaration", spec.Op, spec.Package, spec.Name)
		}
		switch spec.Op {
		case "hide":
			edits = append(edits, hideEdit(src, li, d))
			hiddenNames[spec.Name] = true
			if d.kind == "type" {
				hiddenTypes[spec.Name] = true
			}
		case "abstract":
			if d.kind != "type" {
				return nil, mutationPlan{}, fmt.Errorf("abstract %s is a %s, not a type declaration", spec.Name, d.kind)
			}
			switch d.typeBodyKind {
			case "sum", "record":
				edit, err := abstractEdit(src, d)
				if err != nil {
					return nil, mutationPlan{}, err
				}
				edits = append(edits, edit)
			case "alias":
				return nil, mutationPlan{}, fmt.Errorf("abstract %s is a transparent alias; abstraction would change nominal type identity", spec.Name)
			case "abstract":
				return nil, mutationPlan{}, fmt.Errorf("abstract %s is already abstract", spec.Name)
			default:
				panic("unreachable")
			}
		default:
			panic("unreachable")
		}
		plan.Mutations = append(plan.Mutations, mutationReport{Op: spec.Op, Package: spec.Package, Name: spec.Name, Kind: d.kind})
	}
	out := applyByteEdits(src, edits)
	out = collapseBlankLines(out)
	for typ := range hiddenTypes {
		var dependents []string
		for name := range model.dependencies[typ] {
			if name == typ || hiddenNames[name] {
				continue
			}
			dependents = append(dependents, name)
		}
		if len(dependents) != 0 {
			sort.Strings(dependents)
			plan.InterfaceDependents[typ] = dependents
		}
	}
	if len(plan.InterfaceDependents) == 0 {
		plan.InterfaceDependents = nil
	}
	return out, plan, nil
}

func scanInterfaceModel(src []byte, path string) (interfaceModel, error) {
	f, _ := syntax.ParseInterface(src, path)
	if f == nil {
		return interfaceModel{}, fmt.Errorf("baseline interface %s does not parse", path)
	}
	out := interfaceModel{
		decls:        map[string]interfaceDeclInfo{},
		patternDecls: map[string]interfaceDeclInfo{},
		constructors: map[string]bool{},
		recordFields: map[string]bool{},
		typeNames:    map[string]bool{},
		dependencies: map[string]map[string]bool{},
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *syntax.FnDecl:
			if d.Name == nil {
				continue
			}
			info := interfaceDeclInfo{name: d.Name.Name, kind: "fn", sp: d.Sp, attrSp: d.AttrSp}
			if d.Doc != nil {
				info.docSp = d.Doc.Sp
			}
			out.decls[info.name] = info
			out.ordered = append(out.ordered, info)
		case *syntax.LetDecl:
			info := interfaceDeclInfo{kind: "let", sp: d.Sp, attrSp: d.AttrSp}
			if d.Doc != nil {
				info.docSp = d.Doc.Sp
			}
			if v, ok := d.Pat.(*syntax.VarPat); ok && v.Name != nil {
				info.name = v.Name.Name
				out.decls[info.name] = info
				out.ordered = append(out.ordered, info)
				continue
			}
			for _, name := range patternBindingNames(d.Pat) {
				one := info
				one.name = name
				out.patternDecls[name] = one
			}
		case *syntax.TypeDecl:
			if d.Name == nil {
				continue
			}
			info := interfaceDeclInfo{name: d.Name.Name, kind: "type", sp: d.Sp, typeBody: d.Body}
			if d.Doc != nil {
				info.docSp = d.Doc.Sp
			}
			switch body := d.Body.(type) {
			case *syntax.SumBody:
				info.typeBodyKind = "sum"
				for _, v := range body.Variants {
					if v.Name != nil {
						out.constructors[v.Name.Name] = true
					}
				}
			case *syntax.RecordBody:
				info.typeBodyKind = "record"
				for _, field := range body.Fields {
					if field.Name != nil {
						out.recordFields[field.Name.Name] = true
					}
				}
			case *syntax.AliasBody:
				info.typeBodyKind = "alias"
			case *syntax.AbstractBody:
				info.typeBodyKind = "abstract"
			default:
				panic("unreachable")
			}
			out.decls[info.name] = info
			out.typeNames[info.name] = true
			out.ordered = append(out.ordered, info)
		case *syntax.ImportDecl, *syntax.ExternDecl, *syntax.TestDecl:
		default:
			panic("unreachable")
		}
	}
	for typ := range out.typeNames {
		out.dependencies[typ] = map[string]bool{}
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *syntax.FnDecl:
			if d.Name == nil {
				continue
			}
			for _, param := range d.Params {
				addTypeDependencies(out, d.Name.Name, param.Type)
			}
			addTypeDependencies(out, d.Name.Name, d.Ret)
		case *syntax.LetDecl:
			names := patternBindingNames(d.Pat)
			if v, ok := d.Pat.(*syntax.VarPat); ok && v.Name != nil {
				names = []string{v.Name.Name}
			}
			for _, name := range names {
				addTypeDependencies(out, name, d.Type)
			}
		case *syntax.TypeDecl:
			if d.Name == nil {
				continue
			}
			switch body := d.Body.(type) {
			case *syntax.SumBody:
				for _, v := range body.Variants {
					for _, field := range v.Params {
						addTypeDependencies(out, d.Name.Name, field.Type)
					}
				}
			case *syntax.RecordBody:
				for _, field := range body.Fields {
					addTypeDependencies(out, d.Name.Name, field.Type)
				}
			case *syntax.AliasBody:
				addTypeDependencies(out, d.Name.Name, body.Type)
			case *syntax.AbstractBody:
			default:
				panic("unreachable")
			}
		case *syntax.ImportDecl, *syntax.ExternDecl, *syntax.TestDecl:
		default:
			panic("unreachable")
		}
	}
	return out, nil
}

func addTypeDependencies(model interfaceModel, owner string, te syntax.TypeExpr) {
	if te == nil {
		return
	}
	names := map[string]bool{}
	collectLocalTypeNames(te, model.typeNames, names)
	for name := range names {
		model.dependencies[name][owner] = true
	}
}

func collectLocalTypeNames(te syntax.TypeExpr, local, out map[string]bool) {
	switch t := te.(type) {
	case *syntax.TypeVar:
	case *syntax.TypeName:
		if t.Qual == nil && t.Name != nil && local[t.Name.Name] {
			out[t.Name.Name] = true
		}
	case *syntax.TypeApp:
		collectLocalTypeNames(t.Ctor, local, out)
		for _, arg := range t.Args {
			collectLocalTypeNames(arg, local, out)
		}
	case *syntax.TypeFn:
		for _, param := range t.Params {
			collectLocalTypeNames(param.Type, local, out)
		}
		collectLocalTypeNames(t.Ret, local, out)
	case *syntax.TypeTuple:
		for _, elem := range t.Elems {
			collectLocalTypeNames(elem, local, out)
		}
	case *syntax.TypeRecord:
		for _, field := range t.Fields {
			collectLocalTypeNames(field.Type, local, out)
		}
	default:
		panic("unreachable")
	}
}

func patternBindingNames(pat syntax.Pat) []string {
	var out []string
	var walk func(syntax.Pat)
	walk = func(p syntax.Pat) {
		switch x := p.(type) {
		case *syntax.WildPat:
		case *syntax.VarPat:
			if x.Name != nil {
				out = append(out, x.Name.Name)
			}
		case *syntax.LitPat:
		case *syntax.CtorPat:
			for _, arg := range x.Args {
				walk(arg.Pat)
			}
			for _, field := range x.Fields {
				if field.Pat != nil {
					walk(field.Pat)
				} else if field.Name != nil {
					out = append(out, field.Name.Name)
				}
			}
		case *syntax.TuplePat:
			for _, elem := range x.Elems {
				walk(elem)
			}
		case *syntax.RecordPat:
			for _, field := range x.Fields {
				if field.Pat != nil {
					walk(field.Pat)
				} else if field.Name != nil {
					out = append(out, field.Name.Name)
				}
			}
		case *syntax.ListPat:
			for _, elem := range x.Elems {
				walk(elem)
			}
			if x.Rest != nil {
				walk(x.Rest)
			}
		case *syntax.OrPat:
			for _, alt := range x.Alts {
				walk(alt)
			}
		case *syntax.TypePat:
			if x.Name != nil {
				out = append(out, x.Name.Name)
			}
		case *syntax.AsPat:
			walk(x.Pat)
			if x.Name != nil {
				out = append(out, x.Name.Name)
			}
		default:
			panic("unreachable")
		}
	}
	if pat != nil {
		walk(pat)
	}
	return out
}

func hideEdit(src []byte, li *diag.LineIndex, d interfaceDeclInfo) byteEdit {
	start := d.sp.Start
	if !d.attrSp.IsZero() && d.attrSp.Start < start {
		start = d.attrSp.Start
	}
	if !d.docSp.IsZero() && d.docSp.Start < start {
		start = d.docSp.Start
	}
	startLine := li.Pos(start).Line
	lineStart, _ := li.LineBounds(startLine)
	start = lineStart
	for line := startLine - 1; line >= 1; line-- {
		text := strings.TrimSpace(string(li.LineText(line)))
		if strings.HasPrefix(text, "//gom:") || strings.HasPrefix(text, "///") {
			start, _ = li.LineBounds(line)
			continue
		}
		break
	}
	endLine := li.Pos(d.sp.End).Line
	_, end := li.LineBounds(endLine)
	if end < len(src) && src[end] == '\n' {
		end++
	}
	return byteEdit{start: start, end: end}
}

func abstractEdit(src []byte, d interfaceDeclInfo) (byteEdit, error) {
	if d.typeBody == nil {
		return byteEdit{}, fmt.Errorf("abstract %s has no type body", d.name)
	}
	i := d.typeBody.Span().Start - 1
	for i >= 0 && (src[i] == ' ' || src[i] == '\t' || src[i] == '\r' || src[i] == '\n') {
		i--
	}
	if i < 0 || src[i] != '=' {
		return byteEdit{}, fmt.Errorf("abstract %s rewrite cannot find its type body '='", d.name)
	}
	start := i
	for start > 0 && (src[start-1] == ' ' || src[start-1] == '\t') {
		start--
	}
	return byteEdit{start: start, end: d.sp.End}, nil
}

func applyByteEdits(src []byte, edits []byteEdit) []byte {
	sort.Slice(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	for i := 1; i < len(edits); i++ {
		if edits[i].start < edits[i-1].end {
			panic("overlapping mutation edits")
		}
	}
	out := append([]byte{}, src...)
	for i := len(edits) - 1; i >= 0; i-- {
		e := edits[i]
		next := append([]byte{}, out[:e.start]...)
		next = append(next, out[e.end:]...)
		out = next
	}
	return out
}

var multipleBlankLines = regexp.MustCompile(`\n[ \t]*\n[ \t]*\n+`)

func collapseBlankLines(src []byte) []byte {
	return multipleBlankLines.ReplaceAll(src, []byte("\n\n"))
}

func parseMutationFlags(target string, hides, abstracts []string) ([]mutationSpec, error) {
	out := make([]mutationSpec, 0, len(hides)+len(abstracts))
	for _, raw := range hides {
		spec, err := parseMutationSpec("hide", raw, target)
		if err != nil {
			return nil, err
		}
		out = append(out, spec)
	}
	for _, raw := range abstracts {
		spec, err := parseMutationSpec("abstract", raw, target)
		if err != nil {
			return nil, err
		}
		out = append(out, spec)
	}
	return out, nil
}
