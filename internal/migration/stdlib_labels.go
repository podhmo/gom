// Package migration carries migration metadata shared by the opt-in
// rewrite engine and compile-time recovery diagnostics.
package migration

// StdlibLabelRule describes one finite stdlib-label migration target.
type StdlibLabelRule struct {
	Arity  int
	Labels map[int]string // zero-based legacy positional index -> migrated label
	// ExcludePipeCallee marks rewrites whose finite label insertion cannot
	// preserve pipeline orientation (the all-labeled List.append shape).
	ExcludePipeCallee bool
}

// StdlibLabelRules is the migration table for
// `gom fix -migration=stdlib-labels`. The keys are resolved symbol
// identities (package path + "." + symbol name), never source spellings,
// so aliases of the import do not duplicate entries.
var StdlibLabelRules = map[string]StdlibLabelRule{
	"github.com/podhmo/gom/stdlib/str.slice": {
		Arity: 3, Labels: map[int]string{1: "hi"},
	},
	"github.com/podhmo/gom/stdlib/list.range": {
		Arity: 2, Labels: map[int]string{1: "hi"},
	},
	"github.com/podhmo/gom/stdlib/list.fold": {
		Arity: 3, Labels: map[int]string{1: "acc"},
	},
	"github.com/podhmo/gom/stdlib/list.append": {
		Arity: 2, Labels: map[int]string{0: "prefix", 1: "suffix"}, ExcludePipeCallee: true,
	},
	"github.com/podhmo/gom/stdlib/cmp.member": {
		Arity: 3, Labels: map[int]string{1: "x"},
	},
	"github.com/podhmo/gom/stdlib/cmp.pair_eq": {
		Arity: 2, Labels: map[int]string{1: "eb"},
	},
	"github.com/podhmo/gom/stdlib/cmp.pair_ord": {
		Arity: 2, Labels: map[int]string{1: "ob"},
	},
	"github.com/podhmo/gom/stdlib/cmp.result_eq": {
		Arity: 2, Labels: map[int]string{1: "ee"},
	},
	"github.com/podhmo/gom/stdlib/cmp.result_ord": {
		Arity: 2, Labels: map[int]string{1: "oe"},
	},
}
