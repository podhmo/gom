package iface

import (
	"slices"
	"strings"

	"github.com/podhmo/gom/internal/syntax"
)

// priorMemberNames returns every member named by a prior interface,
// independent of signature preservation. Regeneration uses membership
// as the author's explicit public API intent; absent implementation
// members stay hidden by omission.
func priorMemberNames(src []byte) map[string]bool {
	if len(src) == 0 {
		return nil
	}
	f, _ := syntax.ParseInterface(src, "<prior>.gomi")
	if f == nil {
		return nil
	}
	out := map[string]bool{}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *syntax.FnDecl:
			if d.Name != nil {
				out[d.Name.Name] = true
			}
		case *syntax.LetDecl:
			names := map[string]bool{}
			bindNames(d.Pat, names)
			for name := range names {
				out[name] = true
			}
		case *syntax.TypeDecl:
			if d.Name != nil {
				out[d.Name.Name] = true
			}
		case *syntax.ImportDecl, *syntax.TestDecl, *syntax.ExternDecl:
		default:
			panic("unreachable")
		}
	}
	return out
}

// priorMemberOffsets indexes the byte offset of each public member
// declaration in a prior interface. Regeneration uses the offsets only
// to point positive-only contract diagnostics back at the declaration
// the implementation no longer provides.
func priorMemberOffsets(src []byte) map[string]int {
	if len(src) == 0 {
		return nil
	}
	f, _ := syntax.ParseInterface(src, "<prior>.gomi")
	if f == nil {
		return nil
	}
	out := map[string]int{}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *syntax.FnDecl:
			if d.Name != nil {
				out[d.Name.Name] = d.Sp.Start
			}
		case *syntax.LetDecl:
			names := map[string]bool{}
			bindNames(d.Pat, names)
			for name := range names {
				out[name] = d.Sp.Start
			}
		case *syntax.TypeDecl:
			if d.Name != nil {
				out[d.Name.Name] = d.Sp.Start
			}
		case *syntax.ImportDecl, *syntax.TestDecl, *syntax.ExternDecl:
		default:
			panic("unreachable")
		}
	}
	return out
}

// priorAbstractTypes parses abstract type declarations in a prior
// interface and returns their type-parameter counts. Regeneration may
// carry an abstract claim only while that header shape is unchanged.
func priorAbstractTypes(src []byte) map[string]int {
	if len(src) == 0 {
		return nil
	}
	f, _ := syntax.ParseInterface(src, "<prior>.gomi")
	if f == nil {
		return nil
	}
	out := map[string]int{}
	for _, decl := range f.Decls {
		d, ok := decl.(*syntax.TypeDecl)
		if !ok || d.Name == nil {
			continue
		}
		if _, ok := d.Body.(*syntax.AbstractBody); ok {
			out[d.Name.Name] = len(d.Params)
		}
	}
	return out
}

// importAliases maps the interface's rendered import qualifiers to
// their canonical import kind+paths. Kind and path, not collision-dependent
// alias numbering, are the stable identity member signatures compare:
// a Gom package and its raw Go implementation can share one path.
func importAliases(src []byte) map[string]string {
	f, _ := syntax.ParseInterface(src, "<prior>.gomi")
	if f == nil {
		return nil
	}
	out := map[string]string{}
	for _, decl := range f.Decls {
		im, ok := decl.(*syntax.ImportDecl)
		if !ok {
			continue
		}
		alias := pathBase(im.Path)
		if im.Name != nil && im.Name.Name != "" {
			alias = im.Name.Name
		}
		kind := "gom:"
		if im.Go {
			kind = "go:"
		}
		out[alias] = kind + canonicalIfaceImportPath(im.Path)
	}
	return out
}

// canonicalIfaceImportPath unfolds the toolchain stdlib short names
// for signature comparison. It is hand-mirrored from gomimport's
// stdlib table because iface sits below the import loader.
func canonicalIfaceImportPath(path string) string {
	switch path {
	case "ascii", "cmp", "list", "option", "result", "str":
		return "github.com/podhmo/gom/stdlib/" + path
	default:
		return path
	}
}

func canonicalMemberText(text string, aliases map[string]string) string {
	return normalizeQualifiers(canonicalSig(text), aliases)
}

// normalizeQualifiers rewrites qualifier prefixes to their import
// paths inside an already canonical signature. The rewriting is only
// a comparison key, not surface syntax, so path characters need no
// escaping.
func normalizeQualifiers(sig string, aliases map[string]string) string {
	keys := make([]string, 0, len(aliases))
	for alias := range aliases {
		keys = append(keys, alias)
	}
	slices.SortFunc(keys, func(a, b string) int { return len(b) - len(a) })

	var out strings.Builder
	inRaw, inString, escaped := false, false, false
	for i := 0; i < len(sig); {
		c := sig[i]
		if inRaw {
			out.WriteByte(c)
			if c == '`' {
				inRaw = false
			}
			i++
			continue
		}
		if inString {
			out.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			i++
			continue
		}
		if c == '`' {
			inRaw = true
			out.WriteByte(c)
			i++
			continue
		}
		if c == '"' {
			inString = true
			out.WriteByte(c)
			i++
			continue
		}
		if i == 0 || !isIdentByte(sig[i-1]) {
			matched := false
			for _, alias := range keys {
				needle := alias + "."
				if strings.HasPrefix(sig[i:], needle) {
					out.WriteByte('<')
					out.WriteString(aliases[alias])
					out.WriteString(">.")
					i += len(needle)
					matched = true
					break
				}
			}
			if matched {
				continue
			}
		}
		out.WriteByte(c)
		i++
	}
	return out.String()
}

func isIdentByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
