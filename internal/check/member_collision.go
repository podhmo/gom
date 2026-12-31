package check

import (
	"fmt"

	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/types"
)

// memberFieldGoName is the emitted Go struct-field name of one record
// field or variant payload slot. Positional payload slots use the
// V0/V1 names codegen emits, so a named `v0` field collides with them
// just as two camelization spellings collide with each other.
func memberFieldGoName(f *fieldInfo) string {
	if f.name != "" {
		return core.ExportName(f.name)
	}
	if f.label != "" {
		return core.ExportName(f.label)
	}
	return fmt.Sprintf("V%d", f.index)
}

func memberFieldDesc(f *fieldInfo) string {
	if f.name != "" {
		return fmt.Sprintf("%q", f.name)
	}
	if f.label != "" {
		return fmt.Sprintf("~%q", f.label)
	}
	return fmt.Sprintf("positional payload %d", f.index)
}

// checkMemberFieldCollisions rejects duplicate emitted member names
// inside one record or one variant payload. These members share Go's
// per-type namespace; unlike package-scope private declarations,
// codegen has no silent suffix rule that would keep the output valid.
func (c *checker) checkMemberFieldCollisions(owner string, fields []*fieldInfo) {
	seen := map[string]*fieldInfo{}
	for _, f := range fields {
		emitted := memberFieldGoName(f)
		prev, dup := seen[emitted]
		if !dup {
			seen[emitted] = f
			continue
		}
		c.diags.Add(diag.Error("E0421",
			fmt.Sprintf("%s members %s and %s both emit Go member %q", owner, memberFieldDesc(prev), memberFieldDesc(f), emitted)).
			At(f.sp).
			Set("owner", owner).
			Set("emitted", emitted).
			Set("members", []string{memberFieldDesc(prev), memberFieldDesc(f)}))
	}
}

func (c *checker) memberCollisionAt(sp diag.Span, msg, owner, emitted string, members []string) {
	c.diags.Add(diag.Error("E0421", msg).
		At(sp).
		Set("owner", owner).
		Set("emitted", emitted).
		Set("members", members))
}

func recordEmitsStruct(ti *typeInfo) bool {
	if ti == nil || ti.kind != kindRecord {
		return false
	}
	if len(ti.fields) != 1 {
		return true
	}
	// DefinedField's rule lives in tdecl.go over the typed interface:
	// a one-field record emits as `type X F` unless F is a bare type
	// parameter. The checker still has the field type here, so use the
	// same shape test without round-tripping through TypeDecl.
	_, bareParam := types.Chase(ti.fields[0].typ).(*types.Var)
	return bareParam
}
