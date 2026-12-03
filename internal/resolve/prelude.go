package resolve

import (
	_ "embed"
	"fmt"
	"sync"

	"github.com/podhmo/gom/internal/syntax"
)

// preludePath is the logical source identity of the builtin
// Option/Result declarations. Like the embedded stdlib sources
// (stdlib/list/list.gom), it is not a host path: the bytes travel
// inside the toolchain binary and consumers resolve them through
// BuiltinPreludeSource.
const preludePath = "stdlib/prelude.gom"

//go:embed prelude.gom
var preludeSrc []byte

var preludeFile = sync.OnceValue(func() *syntax.File {
	f, err := syntax.Parse(preludeSrc, preludePath)
	if f == nil {
		panic(fmt.Sprintf("resolve: builtin prelude does not parse: %v", err))
	}
	return f
})

// BuiltinPreludeSource returns the logical path and exact bytes of
// the compiler-owned builtin declaration source. Tooling that
// resolves declaration spans (diagnostic rendering, `gom inspect`)
// notes these bytes the same way as the embedded stdlib sources.
func BuiltinPreludeSource() (string, []byte) {
	return preludePath, preludeSrc
}

// preludeDecl looks up one type declaration of the parsed builtin
// prelude by name.
func preludeDecl(name string) *syntax.TypeDecl {
	for _, d := range preludeFile().Decls {
		td, ok := d.(*syntax.TypeDecl)
		if ok && td.Name != nil && td.Name.Name == name {
			return td
		}
	}
	panic(fmt.Sprintf("resolve: builtin prelude lacks type %s", name))
}

// preludeVariant looks up one constructor variant of a prelude sum
// type declaration.
func preludeVariant(td *syntax.TypeDecl, name string) *syntax.Variant {
	sb, ok := td.Body.(*syntax.SumBody)
	if !ok {
		panic(fmt.Sprintf("resolve: builtin prelude type %s is not a sum", td.Name.Name))
	}
	for i := range sb.Variants {
		v := &sb.Variants[i]
		if v.Name != nil && v.Name.Name == name {
			return v
		}
	}
	panic(fmt.Sprintf("resolve: builtin prelude %s lacks variant %s", td.Name.Name, name))
}
