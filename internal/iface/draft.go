package iface

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/podhmo/gom/internal/check"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/format"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/syntax"
	"github.com/podhmo/gom/internal/types"
)

// Source is one compiled .gom file as gom info needs it: the parse
// tree (declaration order, doc comments) plus its typed declarations
// (resolved signature types).
type Source struct {
	AST   *syntax.File
	Typed *check.File
}

// Draft renders a .gomi interface draft for the given sources
// (docs/spec.md section 7.7): every non-test top-level member with
// its doc comment, signatures resolved to their inferred types. The
// sources are the .gom files of one package — today usually a
// single file, since same-package multi-file scope is still open
// (docs/open-questions.md). The output is canonical text; gom info
// writes it only when it differs from the existing file.
//
// The initial draft is a starting point: it publishes every member,
// so the author trims what should stay private and may replace a
// concrete `type T = ...` with the abstract `type T`. Regeneration
// keeps that explicit surface as the API boundary: a lowercase value
// member absent from both the prior public declarations and private
// claims is drafted as a new `//gom:private` claim instead of being
// published by default.
//
// prior, when non-nil, is the previous .gomi text. Its
// `//gom:mutable` directives carry across regeneration onto the
// same-named type declarations — the mark is an author's claim
// about an impl-invisible type, which nothing in the .gom sources
// can re-derive. `//gom:noescape` and `//gom:result-notaint`
// carry only for extern members whose canonical signature is
// unchanged: bodies of ordinary declarations are re-inferred, and
// a rewritten extern signature invalidates the old positional claim.
func Draft(srcs []Source, prior []byte) []byte {
	return DraftWithPriorSurface(srcs, prior, nil)
}

// DroppedPrivateClaim is a `//gom:private` claim regeneration did
// not carry. An exact claim drops when its declaration no longer matches
// the implementation member it names; any claim drops when the prior
// interface also carries an explicit public declaration for that member.
type DroppedPrivateClaim struct {
	Name              string
	Text              string
	Declaration       string
	Offset            int
	ContradictsPublic bool
	Repaired          bool
}

// SuppressedPrivateReference is a newly drafted public type declaration
// omitted because it references a private same-package type, which would
// make the interface artifact itself ill-typed.
type SuppressedPrivateReference struct {
	Member    string
	Reference string
	Offset    int
}

// PrivateReferenceConflict is an explicitly public prior member whose
// typed surface references a private same-package type. Unlike a new
// public type draft, such a member is neither suppressed nor silently
// kept: regeneration must fail so the author chooses the visibility
// repair explicitly.
type PrivateReferenceConflict struct {
	Member    string
	Reference string
	Span      diag.Span
}

// PositiveContractViolation is an existing positive interface contract
// that positive-only regeneration cannot preserve. Offset positions a
// missing prior declaration inside the prior interface; Span positions
// an implementation member whose current shape broke the contract.
type PositiveContractViolation struct {
	Member string
	Reason string
	Offset int
	Span   diag.Span
}

// DraftWithPriorSurface is Draft with the prior interface's typed
// surface when the caller can compile it. The typed surface lets
// regeneration tell whether an author-edited spelling denotes the same
// expanded signature; prior bytes alone only preserve directives and
// exact canonical declarations.
func DraftWithPriorSurface(srcs []Source, prior []byte, priorSurface *Package) []byte {
	text, _ := DraftWithPriorSurfaceDetailed(srcs, prior, priorSurface)
	return text
}

// DraftWithPriorSurfaceDetailed is DraftWithPriorSurface plus the
// regeneration findings a driver can report next to the draft.
func DraftWithPriorSurfaceDetailed(srcs []Source, prior []byte, priorSurface *Package) ([]byte, []DroppedPrivateClaim) {
	text, dropped, _, _ := DraftWithPriorSurfaceFindings(srcs, prior, priorSurface, false)
	return text, dropped
}

// DraftWithPriorSurfaceFindings is the full draft result: text, dropped
// private claims, and public type declarations suppressed because they
// reference private same-package types.
func DraftWithPriorSurfaceFindings(srcs []Source, prior []byte, priorSurface *Package, repairPrivate bool) ([]byte, []DroppedPrivateClaim, []SuppressedPrivateReference, []PrivateReferenceConflict) {
	text, dropped, suppressed, conflicts, _ := draftWithPriorSurface(srcs, prior, priorSurface, repairPrivate)
	return text, dropped, suppressed, conflicts
}

// DraftWithPriorSurfacePositiveOnlyFindings is the positive-only
// regeneration mode: an existing interface's positive declarations are
// preserved, while members absent from both that positive surface and
// private claims are hidden by omission rather than drafted as new
// public declarations or new private claims.
func DraftWithPriorSurfacePositiveOnlyFindings(srcs []Source, prior []byte, priorSurface *Package, repairPrivate bool) ([]byte, []DroppedPrivateClaim, []SuppressedPrivateReference, []PrivateReferenceConflict, []PositiveContractViolation) {
	return draftWithPriorSurfaceMode(srcs, prior, priorSurface, repairPrivate, nil, true, true, false)
}

// DraftWithPriorSurfaceMigrationFindings is the explicit private-claim
// migration. It uses positive-only visibility but ignores existing
// private claims so they are absent from the migrated draft. The caller
// must verify the semantic public surface before accepting the result.
func DraftWithPriorSurfaceMigrationFindings(srcs []Source, prior []byte, priorSurface *Package) ([]byte, []DroppedPrivateClaim, []SuppressedPrivateReference, []PrivateReferenceConflict, []PositiveContractViolation) {
	return draftWithPriorSurfaceMode(srcs, prior, priorSurface, false, nil, true, true, true)
}

// DraftWithPriorSurfaceRepairDetailed is DraftWithPriorSurfaceDetailed with
// explicit repair of stale exact private claims. Repair is opt-in because it
// rewrites author intent metadata instead of surfacing the drift for review.
func DraftWithPriorSurfaceRepairDetailed(srcs []Source, prior []byte, priorSurface *Package, repairPrivate bool) ([]byte, []DroppedPrivateClaim) {
	text, dropped, _, _ := DraftWithPriorSurfaceFindings(srcs, prior, priorSurface, repairPrivate)
	return text, dropped
}

func draftWithPriorSurface(srcs []Source, prior []byte, priorSurface *Package, repairPrivate bool) ([]byte, []DroppedPrivateClaim, []SuppressedPrivateReference, []PrivateReferenceConflict, []PositiveContractViolation) {
	return draftWithPriorSurfaceMode(srcs, prior, priorSurface, repairPrivate, nil, true, false, false)
}

func draftWithPriorSurfaceMode(srcs []Source, prior []byte, priorSurface *Package, repairPrivate bool, hiddenTypes map[string]bool, detectHidden bool, positiveOnly bool, dropPrivateClaims bool) ([]byte, []DroppedPrivateClaim, []SuppressedPrivateReference, []PrivateReferenceConflict, []PositiveContractViolation) {
	d := &drafter{
		hiddenTypes:   hiddenTypes,
		repairPrivate: repairPrivate,
		positiveOnly:  positiveOnly,
		vars:          map[*types.Var]string{},
		imports:       map[importKey]imp{},
		varCount:      0,
	}
	for _, name := range ScanMutable(prior) {
		if d.mutable == nil {
			d.mutable = map[string]bool{}
		}
		d.mutable[name] = true
	}
	d.noescape = ScanNoescape(prior)
	d.notaint = ScanNotaint(prior)
	d.priorSigs, d.priorPkg = priorSigTexts(prior)
	d.unknownTop, d.unknownMember = scanUnknownDirectives(prior)
	d.priorMembers = priorMemberNames(prior)
	d.priorOffsets = priorMemberOffsets(prior)
	d.priorDecls = priorPublicDeclTexts(prior)
	d.priorSurface = priorSurface
	d.private = scanPrivate(prior)
	if dropPrivateClaims {
		d.private = nil
	}
	d.abstract = scanAbstract(prior)
	d.priorAbstract = priorAbstractTypes(prior)
	d.preferredAlias, d.priorAliases = priorImportAliases(prior)
	d.usedAlias = map[string]importKey{}
	for alias, key := range d.priorAliases {
		d.usedAlias[alias] = key
	}
	d.reservedAlias = sourceMemberNames(srcs)
	var out strings.Builder
	pkg := ""
	for _, s := range srcs {
		if s.AST != nil && s.AST.PackageName() != "" {
			pkg = s.AST.PackageName()
			break
		}
		if s.Typed != nil && s.Typed.Package != "" {
			pkg = s.Typed.Package
			break
		}
	}
	// Directives are claims about this package's implementation. A
	// prior file reused as another package's draft (for example through
	// `gom info -o`) must not transplant those claims even when a
	// signature happens to match.
	if d.priorPkg != pkg {
		d.mutable = nil
		d.noescape = nil
		d.notaint = nil
		d.priorSigs = nil
		d.unknownTop = nil
		d.unknownMember = nil
		d.priorMembers = nil
		d.priorOffsets = nil
		d.priorDecls = nil
		d.priorSurface = nil
		d.private = nil
		d.abstract = nil
		d.priorAbstract = nil
		d.preferredAlias = nil
		d.priorAliases = nil
		d.usedAlias = nil
	}
	if positiveOnly && d.priorPkg == pkg {
		for _, im := range priorImportList(prior) {
			if _, ok := d.imports[im.key]; !ok {
				d.imports[im.key] = im
			}
		}
	}

	fmt.Fprintf(&out, "package %s\n", pkg)

	d.implMembers = map[string]*Member{}
	for _, s := range srcs {
		for name, m := range Surface(s.Typed).Members {
			if _, exists := d.implMembers[name]; !exists {
				d.implMembers[name] = m
			}
		}
	}

	var body strings.Builder
	for _, s := range srcs {
		d.file(&body, s)
	}

	// Positive-only regeneration treats removal of an already hidden
	// implementation member as implementation-only too. Claims for such
	// members have no candidate declaration to compare against, so carry
	// them verbatim instead of deleting the author's hidden intent.
	if d.positiveOnly {
		for _, name := range slices.Sorted(maps.Keys(d.private)) {
			if d.usedPrivate[name] || d.priorMembers[name] {
				continue
			}
			claim := d.private[name]
			d.privateLines = append(d.privateLines, "//gom:private "+d.rewrittenPrivateClaim(claim.text))
		}
	}

	// A member hidden behind a private claim is not rendered, but its
	// unknown directives still need forward-compatible preservation.
	// Without attachment semantics to keep, they join the top-level block.
	if len(d.unknownMember) > 0 {
		names := make([]string, 0, len(d.unknownMember))
		for name := range d.unknownMember {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			if !d.unknownUsed[name] {
				d.unknownTop = append(d.unknownTop, d.unknownMember[name]...)
			}
		}
	}

	if d.positiveOnly {
		d.pruneUnusedImports(body.String(), d.privateLines)
	}

	// Imports are collected while rendering — emit them now, sorted
	// by path and import kind for determinism.
	keys := make([]importKey, 0, len(d.imports))
	for key := range d.imports {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b importKey) int {
		if c := strings.Compare(a.path, b.path); c != 0 {
			return c
		}
		if a.goImport == b.goImport {
			return 0
		}
		if a.goImport {
			return 1
		}
		return -1
	})
	if len(keys) > 0 {
		out.WriteByte('\n')
		for _, key := range keys {
			im := d.imports[key]
			if key.goImport {
				if im.alias != pathBase(key.path) {
					fmt.Fprintf(&out, "import go %s %q\n", im.alias, key.path)
				} else {
					fmt.Fprintf(&out, "import go %q\n", key.path)
				}
			} else {
				if im.alias != pathBase(key.path) {
					fmt.Fprintf(&out, "import %s %q\n", im.alias, key.path)
				} else {
					fmt.Fprintf(&out, "import %q\n", key.path)
				}
			}
		}
	}
	// Sections are separated by a blank line; the file ends with a
	// single newline.
	text := strings.TrimRight(body.String(), "\n")
	if len(d.unknownTop) > 0 {
		unknown := strings.Join(d.unknownTop, "\n")
		if text != "" {
			text = unknown + "\n\n" + text
		} else {
			text = unknown
		}
	}
	if len(d.privateLines) > 0 {
		slices.Sort(d.privateLines)
		priv := strings.Join(d.privateLines, "\n")
		if text != "" {
			text = priv + "\n\n" + text
		} else {
			text = priv
		}
	}
	if len(keys) > 0 && text != "" {
		out.WriteByte('\n')
	}
	if text != "" {
		out.WriteByte('\n')
		out.WriteString(text)
		out.WriteByte('\n')
	}
	raw := []byte(out.String())
	finish := func(text []byte) ([]byte, []DroppedPrivateClaim, []SuppressedPrivateReference, []PrivateReferenceConflict, []PositiveContractViolation) {
		if detectHidden {
			public := priorMemberNames(text)
			hidden := map[string]bool{}
			for name, m := range d.implMembers {
				if m.Kind == MemberType && !public[name] {
					hidden[name] = true
				}
			}
			if !equalStringSets(hidden, hiddenTypes) {
				return draftWithPriorSurfaceMode(srcs, prior, priorSurface, repairPrivate, hidden, true, positiveOnly, dropPrivateClaims)
			}
		}
		return text, d.droppedPrivate, d.suppressed, d.conflicts, d.positiveContractViolations()
	}
	formatted, diags := format.Source(raw, "<draft>.gomi", true)
	if !diags.HasError() && len(formatted) != 0 {
		return finish(formatted)
	}
	return finish(raw)
}

// importKey distinguishes a Gom package import from a raw Go import of
// the same path. The two can coexist because a library's `.gomi` and
// its generated Go implementation share one package directory.
type importKey struct {
	path     string
	goImport bool
}

// imp is one needed import: its key and the alias the draft qualifies
// names with.
type imp struct {
	key   importKey
	alias string
}

// drafter carries the mutable state of one draft rendering:
// type-variable naming (per declaration) and the imports the emitted
// types refer to.
type drafter struct {
	vars           map[*types.Var]string // var → display name, reset per decl
	varCount       int
	imports        map[importKey]imp            // import kind+path → import
	usedAlias      map[string]importKey         // alias → import (collision detection)
	preferredAlias map[importKey]string         // import → alias carried from the prior interface
	priorAliases   map[string]importKey         // prior alias → import, for claim rewriting
	reservedAlias  map[string]bool              // member names an import alias must not rebind
	mutable        map[string]bool              // carried `//gom:mutable` names
	noescape       map[string][]int             // prior `//gom:noescape` indices by member
	notaint        map[string][]int             // prior `//gom:result-notaint` indices by member
	priorSigs      map[string]string            // canonical prior member signatures
	priorMembers   map[string]bool              // members explicitly present in the prior interface
	priorOffsets   map[string]int               // prior member declaration offsets
	priorDecls     map[string]priorDeclText     // reusable prior declaration text
	priorSurface   *Package                     // typed prior surface when available
	implMembers    map[string]*Member           // implementation surface by member name
	priorPkg       string                       // package clause of the prior interface
	private        map[string]privateClaim      // file-level private claims by member
	usedPrivate    map[string]bool              // private claims matched while rendering implementation members
	repairPrivate  bool                         // rewrite stale exact private claims
	positiveOnly   bool                         // omit new members instead of publishing or claiming them
	hiddenTypes    map[string]bool              // implementation types absent from the rendered public surface
	privateLines   []string                     // claims carried into this draft
	droppedPrivate []DroppedPrivateClaim        // claims dropped because the implementation drifted or public intent contradicts them
	suppressed     []SuppressedPrivateReference // invalid new public type drafts omitted pending explicit visibility repair
	conflicts      []PrivateReferenceConflict   // explicit public members whose typed surface references hidden types
	abstract       map[string]bool              // attached abstract claims by type
	priorAbstract  map[string]int               // prior abstract type parameter counts
	unknownTop     []string                     // unattached unknown directives carried verbatim
	unknownMember  map[string][]string          // unknown directives carried before a member
	unknownUsed    map[string]bool              // member names whose unknown directives were emitted
}

// file renders one source's declarations into w, in surface order.
func (d *drafter) file(w *strings.Builder, s Source) {
	if s.AST == nil || s.Typed == nil || s.AST.TestOnly {
		return
	}
	typed := typedByName(s.Typed)
	// Member order follows the written declarations; doc comments
	// ride along from the surface decl.
decls:
	for _, decl := range s.AST.Decls {
		d.vars = map[*types.Var]string{} // names restart per decl
		d.varCount = 0
		var lines []string
		memberName := ""
		var memberNames []string
		memberLineMap := map[string][]string{}
		valueMember := false
		var typeBody check.TypeBody
		switch decl := decl.(type) {
		case *syntax.FnDecl:
			if decl.TestOnly || decl.Name == nil {
				continue
			}
			valueMember = true
			td, _ := typed[decl.Name.Name].(*check.FnDecl)
			if td == nil {
				continue
			}
			memberName = decl.Name.Name
			memberNames = []string{memberName}
			sig := d.fnDecl(decl.Name.Name, td)
			lines = []string{sig}
			if ne := d.noescapeForFn(decl.Name.Name, sig, td); ne != "" {
				lines = append([]string{ne}, lines...)
			}
			if nt := d.notaintForFn(decl.Name.Name, sig, td); nt != "" {
				lines = append([]string{nt}, lines...)
			}
		case *syntax.LetDecl:
			if decl.TestOnly {
				continue
			}
			valueMember = true
			names := patNames(decl.Pat)
			memberNames = names
			if len(names) == 1 {
				memberName = names[0]
			}
			for _, name := range names {
				memberLines := d.letMember(name, typed[name])
				memberLineMap[name] = memberLines
				lines = append(lines, memberLines...)
			}
		case *syntax.TypeDecl:
			if decl.Name == nil {
				continue
			}
			td, _ := typed[decl.Name.Name].(*check.TypeDecl)
			if td == nil {
				continue
			}
			memberName = decl.Name.Name
			memberNames = []string{memberName}
			lines = d.typeDecl(decl.Name.Name, td)
			typeBody = td.Body
		case *syntax.TestDecl, *syntax.ImportDecl, *syntax.ExternDecl:
			continue
		default:
			panic("unreachable")
		}
		if len(lines) == 0 {
			continue
		}
		if len(memberNames) > 1 {
			wroteMember := false
		memberLoop:
			for _, name := range memberNames {
				memberLines := memberLineMap[name]
				if len(memberLines) == 0 {
					continue
				}
				canonicalMemberDeclaration := declarationLines(memberLines)
				renderedLines := d.carriedPriorSpelling(name, memberLines)
				if d.hideByPrivateClaim(name, canonicalMemberDeclaration, valueMember, d.positiveOnly) {
					continue memberLoop
				}
				if refs := d.privateMemberReferences(name, nil); len(refs) > 0 && d.priorMembers[name] {
					for _, ref := range refs {
						d.conflicts = append(d.conflicts, PrivateReferenceConflict{Member: name, Reference: ref, Span: decl.Span()})
					}
				}
				if !wroteMember {
					writeDoc(w, declDoc(decl))
					wroteMember = true
				}
				if len(d.unknownMember[name]) > 0 {
					if d.unknownUsed == nil {
						d.unknownUsed = map[string]bool{}
					}
					d.unknownUsed[name] = true
				}
				for _, l := range d.unknownMember[name] {
					w.WriteString(l)
					w.WriteByte('\n')
				}
				for _, l := range renderedLines {
					w.WriteString(l)
					w.WriteByte('\n')
				}
			}
			if wroteMember {
				w.WriteByte('\n')
			}
			continue decls
		}
		canonicalDeclaration := declarationLines(lines)
		lines = d.carriedPriorSpelling(memberName, lines)
		if memberName != "" && d.hideByPrivateClaim(memberName, canonicalDeclaration, valueMember, true) {
			continue
		}
		for _, name := range memberNames {
			if refs := d.privateMemberReferences(name, typeBody); len(refs) > 0 {
				if d.priorMembers[name] {
					for _, ref := range refs {
						d.conflicts = append(d.conflicts, PrivateReferenceConflict{Member: name, Reference: ref, Span: decl.Span()})
					}
				} else if !valueMember {
					for _, ref := range refs {
						d.suppressed = append(d.suppressed, SuppressedPrivateReference{Member: name, Reference: ref, Offset: decl.Span().Start})
					}
					continue decls
				}
			}
		}
		writeDoc(w, declDoc(decl))
		if len(d.unknownMember[memberName]) > 0 {
			if d.unknownUsed == nil {
				d.unknownUsed = map[string]bool{}
			}
			d.unknownUsed[memberName] = true
		}
		for _, l := range d.unknownMember[memberName] {
			w.WriteString(l)
			w.WriteByte('\n')
		}
		for _, l := range lines {
			w.WriteString(l)
			w.WriteByte('\n')
		}
		w.WriteByte('\n')
	}
}

// hideByPrivateClaim applies one member's private visibility claim.
// An explicit public declaration wins over a contradictory private claim,
// but the drop is reported: the prior interface then holds both public and
// private intent for one member. Hidden members keep the imports they render
// with: the private directive quotes those qualifiers, and the next scan
// needs the same import table to canonicalize them.
func (d *drafter) hideByPrivateClaim(name, declaration string, valueMember, usePrivateDefault bool) bool {
	if claim, ok := d.private[name]; ok {
		if d.usedPrivate == nil {
			d.usedPrivate = map[string]bool{}
		}
		d.usedPrivate[name] = true
		if d.priorMembers[name] {
			d.droppedPrivate = append(d.droppedPrivate, DroppedPrivateClaim{
				Name:              name,
				Text:              claim.text,
				Declaration:       declaration,
				Offset:            claim.offset,
				ContradictsPublic: true,
			})
			return false
		}
		if claim.durableType && !valueMember {
			d.privateLines = append(d.privateLines, "//gom:private "+d.rewrittenPrivateClaim(claim.text))
			return true
		}
		if claim.canon == canonicalPrivateText(declaration, d.currentAliases()) {
			d.privateLines = append(d.privateLines, "//gom:private "+d.rewrittenPrivateClaim(claim.text))
			return true
		}
		repaired := d.repairPrivate
		d.droppedPrivate = append(d.droppedPrivate, DroppedPrivateClaim{
			Name:        name,
			Text:        claim.text,
			Declaration: declaration,
			Offset:      claim.offset,
			Repaired:    repaired,
		})
		if repaired {
			d.privateLines = append(d.privateLines, "//gom:private "+canonicalSig(declaration))
			return true
		}
		if d.positiveOnly {
			d.privateLines = append(d.privateLines, "//gom:private "+d.rewrittenPrivateClaim(claim.text))
			return true
		}
		return false
	}
	if usePrivateDefault && d.positiveOnly && d.priorMembers != nil && !d.priorMembers[name] {
		return true
	}
	if usePrivateDefault && !d.positiveOnly && valueMember && d.priorMembers != nil && !d.priorMembers[name] {
		d.privateLines = append(d.privateLines, "//gom:private "+canonicalSig(declaration))
		return true
	}
	return false
}

// pruneUnusedImports drops imports whose qualifiers no longer appear in
// the positive-only output. Members hidden by absence are not rendered
// and generate no private claim, so their signature-only imports must
// not become implementation-only diff noise. Carried private claims are
// scanned too: their quoted qualifiers still need the import table for
// the next canonical comparison.
func (d *drafter) pruneUnusedImports(body string, privateLines []string) {
	text := body
	for _, line := range privateLines {
		text += strings.TrimPrefix(line, "//gom:private ") + "\n"
	}
	usedAliases := map[string]bool{}
	for _, ref := range scanQualifierRefs(text) {
		usedAliases[ref.name] = true
	}
	for key, im := range d.imports {
		if !usedAliases[im.alias] {
			delete(d.imports, key)
		}
	}
}

func equalStringSets(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

// privateMemberReferences returns same-package implementation types hidden
// from the rendered public surface that one member's typed public surface
// references. Fn/let signatures are inspected directly. Type declarations
// inspect their exposed body; a type kept abstract exposes no payload or
// field types, so it cannot make the interface ill-typed.
func (d *drafter) privateMemberReferences(memberName string, body check.TypeBody) []string {
	m := d.implMembers[memberName]
	if m == nil {
		return nil
	}
	switch m.Kind {
	case MemberFn, MemberLet:
		return d.privateTypesInTypes(memberName, m.Type)
	case MemberType:
		if d.keepsAbstractType(memberName, m.TParams) {
			return nil
		}
		if body == nil {
			body = m.Body
		}
		return d.privateTypeReferences(memberName, body)
	default:
		panic("unreachable")
	}
}

func (d *drafter) keepsAbstractType(name string, tparams int) bool {
	n, ok := d.priorAbstract[name]
	if d.positiveOnly {
		return ok && n == tparams
	}
	return d.abstract[name] && ok && n == tparams
}

// positiveContractViolations compares the prior positive surface with
// the implementation surface before a positive-only draft is accepted.
// Signature inference may update a member, but the member itself, its
// method contract, and the shape of an abstract type must not vanish
// silently.
func (d *drafter) positiveContractViolations() []PositiveContractViolation {
	if !d.positiveOnly || d.priorMembers == nil {
		return nil
	}
	var out []PositiveContractViolation
	for _, name := range slices.Sorted(maps.Keys(d.priorMembers)) {
		if d.implMembers[name] == nil {
			out = append(out, PositiveContractViolation{
				Member: name,
				Reason: "missing_public_member",
				Offset: d.priorOffsets[name],
			})
		}
	}
	if d.priorSurface != nil {
		for _, name := range slices.Sorted(maps.Keys(d.priorSurface.Members)) {
			prior := d.priorSurface.Members[name]
			impl := d.implMembers[name]
			if prior.MethodName != "" && impl != nil && prior.MethodName != impl.MethodName {
				out = append(out, PositiveContractViolation{
					Member: name,
					Reason: "method_contract_lost",
					Span:   impl.Sp,
				})
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(d.priorAbstract)) {
		impl := d.implMembers[name]
		if impl != nil && impl.Kind == MemberType && impl.TParams != d.priorAbstract[name] {
			out = append(out, PositiveContractViolation{
				Member: name,
				Reason: "abstract_shape_changed",
				Span:   impl.Sp,
			})
		}
	}
	return out
}

// privateTypeReferences returns same-package implementation types hidden by
// private claims that a public type body references. Self-references are
// visible through the declaration itself and are not privacy violations.
func (d *drafter) privateTypeReferences(memberName string, body check.TypeBody) []string {
	var roots []types.Type
	walkField := func(fields []check.TField) {
		for _, f := range fields {
			roots = append(roots, f.Type)
		}
	}
	switch b := body.(type) {
	case *check.SumType:
		for _, v := range b.Variants {
			walkField(v.Fields)
		}
	case *check.RecordType:
		walkField(b.Fields)
	case *check.AliasType:
		roots = append(roots, b.Type)
	case *check.AbstractType, nil:
	default:
		panic("unreachable")
	}
	return d.privateTypesInTypes(memberName, roots...)
}

func (d *drafter) privateTypesInTypes(memberName string, roots ...types.Type) []string {
	found := map[string]bool{}
	var walkType func(types.Type)
	walkType = func(t types.Type) {
		switch t := types.Chase(t).(type) {
		case *types.Con:
			if t.Qual == "" && t.Name != memberName && d.hiddenTypes[t.Name] {
				if m := d.implMembers[t.Name]; m != nil && m.Kind == MemberType {
					found[t.Name] = true
				}
			}
			for _, arg := range t.Args {
				walkType(arg)
			}
		case *types.Func:
			for _, p := range t.Params {
				walkType(p.Type)
			}
			walkType(t.Ret)
		case *types.Tuple:
			for _, e := range t.Elems {
				walkType(e)
			}
		case *types.Go:
			for _, arg := range t.Args {
				walkType(arg)
			}
		case *types.Var, *types.Meta:
		default:
			panic("unreachable")
		}
	}
	for _, root := range roots {
		walkType(root)
	}
	out := make([]string, 0, len(found))
	for name := range found {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// carriedPriorSpelling reuses a prior public declaration when its
// typed surface still denotes the same contract. Transparent aliases
// are chased away in the implementation's inferred signature, so the
// typed comparison — not the rendered text — is what lets an author's
// `Mode` spelling survive regeneration as documentation without giving
// that spelling conformance meaning.
func (d *drafter) carriedPriorSpelling(name string, lines []string) []string {
	if name == "" || d.priorSurface == nil {
		return lines
	}
	decl, ok := d.priorDecls[name]
	if !ok || len(decl.carryAliases) == 0 {
		return lines
	}
	for alias := range decl.carryAliases {
		priorAlias := d.priorSurface.Members[alias]
		implAlias := d.implMembers[alias]
		if priorAlias == nil || implAlias == nil || priorAlias.Kind != MemberType || implAlias.Kind != MemberType ||
			priorAlias.TParams != implAlias.TParams || !typeBodiesEqual(priorAlias.Body, implAlias.Body) {
			return lines
		}
	}
	if !priorSpellingMatches(d.priorSurface.Members[name], d.implMembers[name]) {
		return lines
	}
	if !d.priorQualifierImportsPresent(decl.text) {
		return lines
	}
	var out []string
	for _, line := range lines {
		if strings.HasPrefix(line, "//gom:") {
			out = append(out, line)
		}
	}
	return append(out, d.rewritePriorQualifiers(decl.text))
}

// priorQualifierImportsPresent reports whether every imported qualifier
// used by prior declaration text still has its import in the regenerated
// draft. Fully expanded output can erase a qualifier that appeared only in
// a phantom alias argument; carrying that spelling without its import would
// leave the interface ill-formed.
func (d *drafter) priorQualifierImportsPresent(text string) bool {
	for qualifier := range qualifierNames(text) {
		key, ok := d.priorAliases[qualifier]
		if qualifier == "Go" && !ok { // builtin pseudo-package, not an import
			continue
		}
		if !ok {
			return false
		}
		if _, ok := d.imports[key]; !ok {
			return false
		}
	}
	return true
}

func qualifierNames(text string) map[string]bool {
	out := map[string]bool{}
	for _, ref := range scanQualifierRefs(text) {
		out[ref.name] = true
	}
	return out
}

type qualifierRef struct {
	name       string
	start, end int
}

// scanQualifierRefs finds type qualifiers in interface declaration text.
// It is deliberately small lexical scanning, not parsing, because carried
// declarations keep author formatting; comments and string literals are
// skipped so their contents cannot look like type references.
func scanQualifierRefs(text string) []qualifierRef {
	var out []qualifierRef
	for i := 0; i < len(text); {
		c := text[i]
		if c == '`' || c == '"' {
			i = skipQuoted(text, i)
			continue
		}
		if c == '/' && i+1 < len(text) && (text[i+1] == '/' || text[i+1] == '*') {
			i = skipComment(text, i)
			continue
		}
		if isIdentStart(c) {
			start := i
			i++
			for i < len(text) && isIdentByte(text[i]) {
				i++
			}
			end := i
			if j := skipTrivia(text, end); j < len(text) && text[j] == '.' {
				out = append(out, qualifierRef{name: text[start:end], start: start, end: end})
			}
			continue
		}
		i++
	}
	return out
}

func isIdentStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func skipTrivia(text string, i int) int {
	for i < len(text) {
		switch text[i] {
		case ' ', '\t', '\r', '\n':
			i++
		case '/':
			if i+1 >= len(text) || text[i+1] != '/' && text[i+1] != '*' {
				return i
			}
			i = skipComment(text, i)
		default:
			return i
		}
	}
	return i
}

func skipComment(text string, i int) int {
	if i+1 >= len(text) {
		return len(text)
	}
	if text[i+1] == '/' {
		i += 2
		for i < len(text) && text[i] != '\n' {
			i++
		}
		return i
	}
	i += 2
	for i+1 < len(text) {
		if text[i] == '*' && text[i+1] == '/' {
			return i + 2
		}
		i++
	}
	return len(text)
}

func skipQuoted(text string, i int) int {
	quote := text[i]
	i++
	if quote == '`' {
		for i < len(text) {
			if text[i] == '`' {
				return i + 1
			}
			i++
		}
		return len(text)
	}
	escaped := false
	for i < len(text) {
		c := text[i]
		i++
		if escaped {
			escaped = false
		} else if c == '\\' {
			escaped = true
		} else if c == '"' {
			return i
		}
	}
	return i
}

func (d *drafter) currentAliases() map[string]string {
	out := map[string]string{}
	for key, im := range d.imports {
		kind := "gom:"
		if key.goImport {
			kind = "go:"
		}
		out[im.alias] = kind + key.path
	}
	return out
}

// rewrittenPrivateClaim preserves the author's private declaration text
// while moving its import qualifiers to the aliases used by this draft.
// Alias rewrites are necessary when a new member or import collision
// forces an import to a fresh name; without them the next regeneration
// cannot canonicalize the carried claim through the new import table.
func (d *drafter) rewrittenPrivateClaim(text string) string {
	return d.rewritePriorQualifiers(text)
}

// rewritePriorQualifiers moves qualifier prefixes in prior interface
// text to the aliases used by this draft.
func (d *drafter) rewritePriorQualifiers(text string) string {
	replacements := map[string]string{}
	for alias, key := range d.priorAliases {
		if im, ok := d.imports[key]; ok {
			replacements[alias] = im.alias
		}
	}
	return rewriteQualifierAliases(text, replacements)
}

// rewriteQualifierAliases replaces qualifier prefixes in declaration
// text without touching string literals or identifier interiors. It is
// deliberately small lexical rewriting, not parsing: private claims can
// carry author formatting that the formatter would otherwise rewrite.
func rewriteQualifierAliases(text string, replacements map[string]string) string {
	refs := scanQualifierRefs(text)
	var out strings.Builder
	pos := 0
	for _, ref := range refs {
		replacement, ok := replacements[ref.name]
		if !ok || replacement == ref.name {
			continue
		}
		out.WriteString(text[pos:ref.start])
		out.WriteString(replacement)
		pos = ref.end
	}
	out.WriteString(text[pos:])
	return out.String()
}

// declarationLines drops directive lines from one rendered member;
// private claims compare the declaration itself, not the adjacent
// compiler-managed directives.
func declarationLines(lines []string) string {
	var out []string
	for _, line := range lines {
		if strings.HasPrefix(line, "//gom:") {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// fnDecl renders `fn name (p: T) ... -> R`. Parameter groups come
// from the typed declaration — name (or pattern) and label from the
// typed parameters, the type from the signature.
func (d *drafter) fnDecl(name string, td *check.FnDecl) string {
	var sb strings.Builder
	if td.Method {
		if td.MethodName != "" {
			sb.WriteString("@method(" + td.MethodName + ")\n")
		} else {
			sb.WriteString("@method\n")
		}
	}
	sb.WriteString("fn ")
	start := 0
	if td.Method && len(td.Params) > 0 {
		// An @method signature writes the receiver before the
		// name — `fn (w : W) greet (p : T) -> R`.
		sb.WriteString("(")
		sb.WriteString(patText(td.Params[0].Pat))
		sb.WriteString(": ")
		if len(td.Sig.Params) > 0 {
			d.writeType(&sb, td.Sig.Params[0].Type)
		}
		sb.WriteString(") ")
		start = 1
	}
	sb.WriteString(name)
	for i := start; i < len(td.Params); i++ {
		p := td.Params[i]
		if i < len(td.Sig.Params) {
			fp := td.Sig.Params[i]
			if isUnitPat(p.Pat) {
				sb.WriteString(" ()")
				continue
			}
			sb.WriteString(" (")
			if fp.Label != "" {
				sb.WriteByte('~')
			}
			sb.WriteString(patText(p.Pat))
			sb.WriteString(": ")
			d.writeType(&sb, fp.Type)
			sb.WriteByte(')')
		}
	}
	// A typed `fn` always carries Sig; keep a defensive fallback.
	ret := types.Unit
	if td.Sig != nil {
		ret = td.Sig.Ret
	}
	sb.WriteString(" -> ")
	d.writeType(&sb, ret)
	return sb.String()
}

// scanUnknownDirectives collects unknown `//gom:` directive lines from
// a prior interface for forward-compatible regeneration. Directives in
// a contiguous comment/attribute run directly above a declaration are
// carried with that member; all others are carried as a top-level block.
// The compiler cannot know an unknown directive's attachment rules, so
// this is deliberately positional preservation rather than semantics.
func scanUnknownDirectives(src []byte) ([]string, map[string][]string) {
	if len(src) == 0 {
		return nil, nil
	}
	var unknown []diag.GomDirective
	for _, gd := range diag.ScanGomDirectives(src, "<prior>.gomi") {
		if diag.UnknownGomDirectiveHead(gd.Head) {
			unknown = append(unknown, gd)
		}
	}
	if len(unknown) == 0 {
		return nil, nil
	}

	byLine := map[int]string{}
	if f, diags := syntax.ParseInterface(src, "<prior>.gomi"); f != nil && !diags.HasError() {
		li := diag.NewLineIndex(src)
		for _, decl := range f.Decls {
			name := ""
			switch d := decl.(type) {
			case *syntax.FnDecl:
				if d.Name != nil {
					name = d.Name.Name
				}
			case *syntax.LetDecl:
				names := map[string]bool{}
				bindNames(d.Pat, names)
				for n := range names {
					name = n
					break
				}
			case *syntax.TypeDecl:
				if d.Name != nil {
					name = d.Name.Name
				}
			case *syntax.ImportDecl, *syntax.TestDecl, *syntax.ExternDecl:
			default:
				panic("unreachable")
			}
			if name != "" {
				byLine[li.Pos(decl.Span().Start).Line] = name
			}
		}
	}

	lines := strings.Split(string(src), "\n")
	li := diag.NewLineIndex(src)
	var top []string
	byMember := map[string][]string{}
	for _, gd := range unknown {
		member := ""
		line := li.Pos(gd.Span.Start).Line + 1
		for line <= len(lines) {
			trim := strings.TrimSpace(lines[line-1])
			if trim == "" {
				break
			}
			if strings.HasPrefix(trim, "//") || strings.HasPrefix(trim, "@") {
				line++
				continue
			}
			member = byLine[line]
			break
		}
		if member != "" {
			byMember[member] = append(byMember[member], gd.Text)
		} else {
			top = append(top, gd.Text)
		}
	}
	return top, byMember
}

// priorSigTexts extracts the normalized declaration text of each
// member in a prior .gomi. Escape directives are positional claims,
// so regeneration may carry one only while the extern signature is
// textually unchanged in canonical form; after a parameter reorder
// or type edit the old positions no longer identify the same inputs.
func priorSigTexts(src []byte) (map[string]string, string) {
	if len(src) == 0 {
		return nil, ""
	}
	f, _ := syntax.ParseInterface(src, "<prior>.gomi")
	if f == nil {
		return nil, ""
	}
	out := map[string]string{}
	aliases := importAliases(src)
	add := func(name string, sp diag.Span) {
		if name == "" || sp.Start < 0 || sp.End > len(src) || sp.Start >= sp.End {
			return
		}
		out[name] = canonicalPrivateText(string(src[sp.Start:sp.End]), aliases)
	}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *syntax.FnDecl:
			if d.Name != nil {
				add(d.Name.Name, d.Sp)
			}
		case *syntax.LetDecl:
			names := map[string]bool{}
			bindNames(d.Pat, names)
			for name := range names {
				add(name, d.Sp)
			}
		case *syntax.TypeDecl, *syntax.ImportDecl, *syntax.TestDecl, *syntax.ExternDecl:
			// Escape directives apply only to fn and function-valued let members.
		default:
			panic("unreachable")
		}
	}
	return out, f.PackageName()
}

// canonicalSig renders one member signature through gom fmt's
// interface syntax and then flattens whitespace. The formatter is the
// canonicalization both sides share: `.gomi` files are commonly
// `gom fmt`-formatted, while drafts are compiler-rendered, and the two
// differ in trivia such as `let x: T` versus `let x : T`.
func canonicalSig(s string) string {
	src := []byte("package p\n\n" + s + "\n")
	out, diags := format.Source(src, "<signature>.gomi", true)
	if diags.HasError() || len(out) == 0 {
		return strings.Join(strings.Fields(s), " ")
	}
	text := strings.TrimSpace(string(out))
	if rest, ok := strings.CutPrefix(text, "package p"); ok {
		text = strings.TrimSpace(rest)
	}
	return strings.Join(strings.Fields(text), " ")
}

// carriedDirective renders a prior directive's in-range indices in
// the same canonical shape as an inferred directive. Out-of-range
// and duplicate indices do not carry: the loader would ignore the
// former and the latter have no extra meaning.
func carriedDirective(prefix, name string, idxs []int, n int) string {
	var kept []int
	for _, i := range idxs {
		if i < 0 || i >= n || slices.Contains(kept, i) {
			continue
		}
		kept = append(kept, i)
	}
	if len(kept) == 0 {
		return ""
	}
	idx := make([]string, len(kept))
	for i, v := range kept {
		idx[i] = strconv.Itoa(v)
	}
	return prefix + name + " " + strings.Join(idx, " ")
}

func (d *drafter) carriedNoescape(name, sig string, n int) string {
	if d.priorSigs[name] != canonicalPrivateText(sig, d.currentAliases()) {
		return ""
	}
	return carriedDirective("//gom:noescape ", name, d.noescape[name], n)
}

func (d *drafter) carriedNotaint(name, sig string, n int) string {
	if d.priorSigs[name] != canonicalPrivateText(sig, d.currentAliases()) {
		return ""
	}
	return carriedDirective("//gom:result-notaint ", name, d.notaint[name], n)
}

// noescapeForFn renders the directive for one fn. An extern fn has
// no body the package compile can inspect, so its prior interface is
// the only source of the author's claim. The claim carries only while
// the canonical signature is unchanged: directive indices are positional,
// and a rewrite can move them onto different inputs. A non-extern fn is
// always re-inferred from its body.
func (d *drafter) noescapeForFn(name, sig string, td *check.FnDecl) string {
	if td.Extern {
		if td.Sig == nil {
			return ""
		}
		return d.carriedNoescape(name, sig, len(td.Sig.Params))
	}
	return noescapeLine(name, td)
}

func (d *drafter) notaintForFn(name, sig string, td *check.FnDecl) string {
	if td.Extern {
		if td.Sig == nil {
			return ""
		}
		return d.carriedNotaint(name, sig, len(td.Sig.Params))
	}
	return notaintLine(name, td)
}

// noescapeLine renders the `//gom:noescape` directive the loader
// reads back (spec section 6.1): the parameter positions the
// package's escape analysis proved non-retaining, so an importer's
// check gives a Scope-carrying argument the same judgment. Only
// positions a Scope could actually ride through are listed — a
// parameter whose type is a function or a type variable. Concrete
// non-function parameters cannot carry one, and a `Scope`-typed
// parameter is already non-escaping by rule.
func noescapeLine(name string, td *check.FnDecl) string {
	if td.Sym == nil || td.Sig == nil {
		return ""
	}
	return noescapeDirective(name, td.Sym, td.Sig.Params)
}

// noescapeDirective is noescapeLine over an arbitrary parameter
// list — a `let` member carries no FnDecl but publishes the same
// directive for the same reason.
func noescapeDirective(name string, sym *resolve.Symbol, params []types.FuncParam) string {
	if sym == nil {
		return ""
	}
	var idx []string
	for i := range params {
		if i >= len(sym.Escapes) || sym.Escapes[i] {
			continue
		}
		switch types.Chase(params[i].Type).(type) {
		case *types.Func, *types.Var:
			idx = append(idx, strconv.Itoa(i))
		case *types.Con, *types.Go, *types.Meta, *types.Tuple:
		default:
			panic("unreachable")
		}
	}
	if len(idx) == 0 {
		return ""
	}
	return "//gom:noescape " + name + " " + strings.Join(idx, " ")
}

// notaintLine renders the `//gom:result-notaint` directive the
// loader reads back (spec section 6.1): the parameter positions
// whose products the package's result-taint inference proved the
// result cannot carry, so an importer's check gives a
// Scope-capturing argument the same judgment. Unlike noescape
// every parameter type can produce — there is no type filter —
// and a member without a directive stays "assume tainted".
func notaintLine(name string, td *check.FnDecl) string {
	if td.Sym == nil || td.Sig == nil {
		return ""
	}
	return notaintDirective(name, td.Sym, len(td.Sig.Params))
}

// notaintDirective is notaintLine over an arbitrary parameter
// count — a `let` member carries no FnDecl but publishes the same
// directive for the same reason.
func notaintDirective(name string, sym *resolve.Symbol, n int) string {
	if sym == nil {
		return ""
	}
	var idx []string
	for i := 0; i < n && i < len(sym.ResultTaint); i++ {
		if !sym.ResultTaint[i] {
			idx = append(idx, strconv.Itoa(i))
		}
	}
	if len(idx) == 0 {
		return ""
	}
	return "//gom:result-notaint " + name + " " + strings.Join(idx, " ")
}

// letMember renders the interface line(s) for one name bound by a
// `let`. A `let f = fn x -> x` that check shaped into a function
// declaration publishes a `fn` signature — the arity is part of the
// contract. A generalized value (`Thunk`) or an ordinary binding
// publishes `let name : T`.
func (d *drafter) letMember(name string, td check.Decl) []string {
	switch td := td.(type) {
	case *check.FnDecl:
		if td.Thunk {
			ret := types.Unit
			if td.Sig != nil {
				ret = td.Sig.Ret
			}
			var sb strings.Builder
			fmt.Fprintf(&sb, "let %s : ", name)
			d.writeType(&sb, ret)
			lines := []string{sb.String()}
			if f, ok := types.Chase(ret).(*types.Func); ok {
				if ne := noescapeDirective(name, td.Sym, f.Params); ne != "" {
					lines = append([]string{ne}, lines...)
				}
				if nt := notaintDirective(name, td.Sym, len(f.Params)); nt != "" {
					lines = append([]string{nt}, lines...)
				}
			}
			return lines
		}
		sig := d.fnDecl(name, td)
		lines := []string{sig}
		if ne := d.noescapeForFn(name, sig, td); ne != "" {
			lines = append([]string{ne}, lines...)
		}
		if nt := d.notaintForFn(name, sig, td); nt != "" {
			lines = append([]string{nt}, lines...)
		}
		return lines
	case *check.LetDecl:
		for _, m := range letMembers(td) {
			if m.Name != name {
				continue
			}
			var sb strings.Builder
			fmt.Fprintf(&sb, "let %s : ", name)
			d.writeType(&sb, m.Type)
			sig := sb.String()
			lines := []string{sig}
			// `let f = g` keeps the LetDecl shape but its symbol
			// inherited g's escape flags — publish them so the
			// importer does not fall back to conservative
			// escaping on the alias's parameters.
			var sym *resolve.Symbol
			if vp, ok := td.Pat.(*check.VarPat); ok {
				sym = vp.Sym
			}
			if f, ok := types.Chase(m.Type).(*types.Func); ok {
				var ne, nt string
				if td.Extern {
					ne = d.carriedNoescape(name, sig, len(f.Params))
					nt = d.carriedNotaint(name, sig, len(f.Params))
				} else {
					ne = noescapeDirective(name, sym, f.Params)
					nt = notaintDirective(name, sym, len(f.Params))
				}
				if ne != "" {
					lines = append([]string{ne}, lines...)
				}
				if nt != "" {
					lines = append([]string{nt}, lines...)
				}
			}
			return lines
		}
	case *check.TestDecl, *check.TypeDecl:
		// Tests and type declarations carry no let members.
	default:
		panic("unreachable")
	}
	return nil
}

// typeDecl renders `type Name a b = <body>` (or bare `type Name`
// for an abstract declaration).
func (d *drafter) typeDecl(name string, td *check.TypeDecl) []string {
	var lines []string
	if d.mutable[name] {
		// The prior .gomi marked this type mutable — carry the
		// author's directive across regeneration (spec section
		// 10).
		lines = append(lines, "//gom:mutable "+name)
	}
	var sb strings.Builder
	kw := "type"
	if _, ok := td.Body.(*check.AliasType); ok {
		kw = "type alias"
	}
	fmt.Fprintf(&sb, "%s %s", kw, name)
	for _, v := range td.TypeParams {
		sb.WriteByte(' ')
		sb.WriteString(d.varName(v))
	}
	if d.abstract[name] || d.positiveOnly {
		if d.keepsAbstractType(name, len(td.TypeParams)) {
			if d.abstract[name] {
				lines = append(lines, "//gom:abstract "+name)
			}
			header := sb.String()
			if strings.HasPrefix(header, "type alias ") {
				// An alias implementation can satisfy an abstract interface,
				// but interface syntax has no bare `type alias T` form.
				header = "type " + strings.TrimPrefix(header, "type alias ")
			}
			return append(lines, header)
		}
	}
	switch b := td.Body.(type) {
	case *check.SumType:
		sb.WriteString(" =")
		lines = append(lines, sb.String())
		for _, v := range b.Variants {
			vn := ""
			if v.Sym != nil {
				vn = v.Sym.Name
			}
			var vs strings.Builder
			fmt.Fprintf(&vs, "  | %s", vn)
			for _, f := range v.Fields {
				vs.WriteByte(' ')
				d.writeField(&vs, f)
			}
			lines = append(lines, vs.String())
		}
		return lines
	case *check.RecordType:
		sb.WriteString(" = { ")
		for i, f := range b.Fields {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(f.Name)
			sb.WriteString(" : ")
			d.writeType(&sb, f.Type)
			if f.Tag != "" {
				sb.WriteString(" `")
				sb.WriteString(f.Tag)
				sb.WriteString("`")
			}
		}
		sb.WriteString(" }")
		return append(lines, sb.String())
	case *check.AliasType:
		sb.WriteString(" = ")
		d.writeType(&sb, b.Type)
		return append(lines, sb.String())
	case *check.AbstractType, nil:
		return append(lines, sb.String())
	default:
		panic("unreachable")
	}
}

// writeField renders one sum-variant payload slot: `(name: T)`,
// `(~label: T)` or positional `T`.
func (d *drafter) writeField(sb *strings.Builder, f check.TField) {
	switch {
	case f.Label != "":
		fmt.Fprintf(sb, "(~%s: ", f.Label)
		d.writeType(sb, f.Type)
		sb.WriteByte(')')
	case f.Name != "":
		fmt.Fprintf(sb, "(%s: ", f.Name)
		d.writeType(sb, f.Type)
		sb.WriteByte(')')
	default:
		// Positional payloads are whitespace-separated like type arguments.
		d.writeT(sb, types.Chase(f.Type), precArg)
	}
}

// --- type rendering ---

// writeType renders t in .gomi surface syntax. Type variables take
// their declared name when it is free, else a fresh name from the
// a, b, … sequence; Go-package types and Gom-package constructors
// register the import they need.
func (d *drafter) writeType(sb *strings.Builder, t types.Type) {
	d.writeT(sb, types.Chase(t), precTop)
}

func (d *drafter) writeT(sb *strings.Builder, t types.Type, p prec) {
	wrap := p != precTop && !atom(t, p)
	if wrap {
		sb.WriteByte('(')
	}
	switch t := t.(type) {
	case *types.Var:
		sb.WriteString(d.varName(t))
	case *types.Meta:
		// An unbound meta should not survive in a checked
		// signature; render it as a fresh variable so the draft
		// stays parseable.
		sb.WriteString(d.freshName())
	case *types.Con:
		if t.Qual != "" {
			sb.WriteString(d.qualifier(t.Qual, false))
			sb.WriteByte('.')
		}
		sb.WriteString(t.Name)
		for _, a := range t.Args {
			sb.WriteByte(' ')
			d.writeT(sb, types.Chase(a), precArg)
		}
	case *types.Func:
		for i, fp := range t.Params {
			if i > 0 {
				sb.WriteString(" -> ")
			}
			if fp.Label != "" {
				sb.WriteByte('~')
				sb.WriteString(fp.Label)
				sb.WriteString(": ")
			}
			d.writeT(sb, types.Chase(fp.Type), precParam)
		}
		sb.WriteString(" -> ")
		d.writeT(sb, types.Chase(t.Ret), precTop)
	case *types.Tuple:
		sb.WriteByte('(')
		for i, e := range t.Elems {
			if i > 0 {
				sb.WriteString(", ")
			}
			d.writeT(sb, types.Chase(e), precTop)
		}
		sb.WriteByte(')')
	case *types.Go:
		ref := t.EmissionRef()
		sb.WriteString(d.qualifier(ref.Path, true))
		sb.WriteByte('.')
		sb.WriteString(ref.Name)
		if len(t.Args) > 0 {
			sb.WriteByte('[')
			for i, a := range t.Args {
				if i > 0 {
					sb.WriteString(", ")
				}
				d.writeT(sb, types.Chase(a), precTop)
			}
			sb.WriteByte(']')
		}
	default:
		panic("unreachable")
	}
	if wrap {
		sb.WriteByte(')')
	}
}

// prec mirrors types' printing contexts: argument positions need
// parentheses around applications and functions.
type prec int

const (
	precTop prec = iota
	precArg
	precParam
)

// atom reports whether t needs no parentheses in context p — the
// same rule types' own printer uses.
func atom(t types.Type, p prec) bool {
	switch t := t.(type) {
	case *types.Var, *types.Meta, *types.Tuple, *types.Go:
		return true
	case *types.Con:
		return p != precArg || len(t.Args) == 0
	case *types.Func:
		return false
	default:
		panic("unreachable")
	}
}

// varName gives v a printable name for this declaration: its source
// name when free, else a fresh name. Two distinct variables sharing
// one source name get renamed on second use so the draft's type
// stays correct.
func (d *drafter) varName(v *types.Var) string {
	if n, ok := d.vars[v]; ok {
		return n
	}
	name := v.Name
	if name == "" || d.nameTaken(name, v) {
		name = d.freshName()
	}
	d.vars[v] = name
	return name
}

// nameTaken reports whether name is already assigned to a different
// variable in this declaration.
func (d *drafter) nameTaken(name string, v *types.Var) bool {
	for w, n := range d.vars {
		if n == name && w != v {
			return true
		}
	}
	return false
}

// freshName returns the next name in the a, b, …, z, a1, … sequence.
func (d *drafter) freshName() string {
	n := d.varCount
	d.varCount++
	name := string(rune('a' + n%26))
	if n >= 26 {
		name += fmt.Sprint(n / 26)
	}
	// Skip names already used by a source variable this declaration.
	for d.nameTaken(name, nil) {
		n = d.varCount
		d.varCount++
		name = string(rune('a' + n%26))
		if n >= 26 {
			name += fmt.Sprint(n / 26)
		}
	}
	return name
}

// qualifier returns the alias the draft renders for the declaring
// package path and records the import. The reserved "Go" qualifier
// (Go.Slice and friends, types/builtin.go) is written as-is and
// needs no import.
func (d *drafter) qualifier(path_ string, goImport bool) string {
	if path_ == "Go" {
		return "Go"
	}
	key := importKey{path: path_, goImport: goImport}
	if im, ok := d.imports[key]; ok {
		return im.alias
	}
	alias := pathBase(path_)
	if preferred := d.preferredAlias[key]; preferred != "" {
		alias = preferred
	}
	if d.usedAlias == nil {
		d.usedAlias = map[string]importKey{}
	}
	conflicts := func(a string) bool {
		if a == "Go" || d.reservedAlias[a] {
			return true
		}
		other, taken := d.usedAlias[a]
		return taken && other != key
	}
	if conflicts(alias) {
		base := alias
		for i := 2; ; i++ {
			cand := fmt.Sprintf("%s%d", base, i)
			if !conflicts(cand) {
				alias = cand
				break
			}
		}
	}
	d.usedAlias[alias] = key
	d.imports[key] = imp{key: key, alias: alias}
	return alias
}

// priorImportList returns every import in a prior interface with the
// qualifier it uses there. Unlike priorImportAliases this includes
// unaliased imports: positive-only regeneration may need the import
// table solely to keep a private claim canonical when its implementation
// member has been deleted.
func priorImportList(src []byte) []imp {
	if len(src) == 0 {
		return nil
	}
	f, _ := syntax.ParseInterface(src, "<prior>.gomi")
	if f == nil {
		return nil
	}
	var out []imp
	for _, decl := range f.Decls {
		im, ok := decl.(*syntax.ImportDecl)
		if !ok {
			continue
		}
		alias := pathBase(im.Path)
		if im.Name != nil && im.Name.Name != "" {
			alias = im.Name.Name
		}
		if alias == "_" {
			continue
		}
		key := importKey{path: canonicalIfaceImportPath(im.Path), goImport: im.Go}
		out = append(out, imp{key: key, alias: alias})
	}
	return out
}

// priorImportAliases returns the prior interface's preferred import
// aliases keyed by canonical kind+path, plus the alias reservations those
// imports impose. Keeping the same alias across regeneration matters
// for `//gom:private` claims: their declarations are compared after
// import qualifiers are canonicalized through the interface's import
// table, so letting a newly added colliding import steal an old alias
// would make unchanged private members look changed.
func priorImportAliases(src []byte) (map[importKey]string, map[string]importKey) {
	if len(src) == 0 {
		return nil, nil
	}
	f, _ := syntax.ParseInterface(src, "<prior>.gomi")
	if f == nil {
		return nil, nil
	}
	preferred := map[importKey]string{}
	used := map[string]importKey{}
	for _, decl := range f.Decls {
		im, ok := decl.(*syntax.ImportDecl)
		if !ok || im.Name == nil {
			continue
		}
		key := importKey{path: canonicalIfaceImportPath(im.Path), goImport: im.Go}
		alias := im.Name.Name
		if alias == "_" {
			continue
		}
		if _, exists := used[alias]; exists {
			continue
		}
		preferred[key] = alias
		used[alias] = key
	}
	return preferred, used
}

// sourceMemberNames reserves every top-level member name in the package
// being drafted. An import alias sharing that namespace must not rebind
// it, even when the implementation itself imported the package under a
// different alias.
func sourceMemberNames(srcs []Source) map[string]bool {
	out := map[string]bool{}
	for _, src := range srcs {
		if src.AST == nil {
			continue
		}
		for _, decl := range src.AST.Decls {
			switch d := decl.(type) {
			case *syntax.FnDecl:
				if d.Name != nil {
					out[d.Name.Name] = true
				}
			case *syntax.LetDecl:
				for _, name := range patNames(d.Pat) {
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
	}
	return out
}

// pathBase returns the last element of an import path — the
// conventional package name.
func pathBase(p string) string {
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[i+1:]
	}
	return p
}

// --- helpers ---

// typedByName indexes a typed file's declarations by bound name:
// functions and types by their symbol, lets by every bound variable.
func typedByName(f *check.File) map[string]check.Decl {
	m := map[string]check.Decl{}
	for _, decl := range f.Decls {
		switch decl := decl.(type) {
		case *check.FnDecl:
			if decl.Sym != nil {
				m[decl.Sym.Name] = decl
			}
		case *check.LetDecl:
			for _, mm := range letMembers(decl) {
				m[mm.Name] = decl
			}
		case *check.TypeDecl:
			if decl.Sym != nil {
				m[decl.Sym.Name] = decl
			}
		case *check.TestDecl:
		default:
			panic("unreachable")
		}
	}
	return m
}

// patNames lists the bound variable names of a surface pattern in
// order — the names a `let pat = e` publishes.
func patNames(p syntax.Pat) []string {
	var out []string
	var walk func(p syntax.Pat)
	// A punned `{ name }` field binds the variable `name`; an
	// explicit `name = pat` binds whatever pat binds.
	walkFieldPat := func(f syntax.FieldPat) {
		if f.Punned() {
			if f.Name != nil {
				out = append(out, f.Name.Name)
			}
			return
		}
		walk(f.Pat)
	}
	walk = func(p syntax.Pat) {
		switch p := p.(type) {
		case nil:
		case *syntax.WildPat, *syntax.LitPat:
		case *syntax.VarPat:
			if p.Name != nil {
				out = append(out, p.Name.Name)
			}
		case *syntax.TypePat:
			if p.Name != nil {
				out = append(out, p.Name.Name)
			}
		case *syntax.CtorPat:
			for _, a := range p.Args {
				walk(a.Pat)
			}
			for _, f := range p.Fields {
				walkFieldPat(f)
			}
		case *syntax.TuplePat:
			for _, e := range p.Elems {
				walk(e)
			}
		case *syntax.RecordPat:
			for _, f := range p.Fields {
				walkFieldPat(f)
			}
		case *syntax.ListPat:
			for _, e := range p.Elems {
				walk(e)
			}
			walk(p.Rest)
		case *syntax.OrPat:
			if len(p.Alts) > 0 {
				walk(p.Alts[0])
			}
		case *syntax.AsPat:
			walk(p.Pat)
			if p.Name != nil {
				out = append(out, p.Name.Name)
			}
		default:
			panic("unreachable")
		}
	}
	walk(p)
	return out
}

// patText renders a typed parameter pattern for the draft: a name,
// `_`, `()`, or a tuple `(a, b)`. Refutable forms cannot appear in
// parameter position — they render as `_` defensively.
func patText(p check.Pat) string {
	switch p := p.(type) {
	case nil:
		return "_"
	case *check.WildPat:
		return "_"
	case *check.VarPat:
		if p.Sym != nil {
			return p.Sym.Name
		}
		return "_"
	case *check.LitPat:
		return p.Text
	case *check.TypePat:
		return "_"
	case *check.TuplePat:
		var sb strings.Builder
		sb.WriteByte('(')
		for i, e := range p.Elems {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(patText(e))
		}
		sb.WriteByte(')')
		return sb.String()
	case *check.AsPat:
		return patText(p.Pat)
	case *check.CtorPat, *check.RecordPat, *check.ListPat, *check.OrPat:
		return "_"
	default:
		panic("unreachable")
	}
}

// isUnitPat reports whether p is the `()` parameter pattern.
func isUnitPat(p check.Pat) bool {
	l, ok := p.(*check.LitPat)
	return ok && l.Kind == syntax.LitUnit
}

// declDoc returns the doc comment attached to a surface decl.
func declDoc(d syntax.Decl) *syntax.Comment {
	switch d := d.(type) {
	case *syntax.FnDecl:
		return d.Doc
	case *syntax.LetDecl:
		return d.Doc
	case *syntax.TypeDecl:
		return d.Doc
	case *syntax.TestDecl, *syntax.ImportDecl, *syntax.ExternDecl:
		return nil
	default:
		panic("unreachable")
	}
}

// writeDoc emits `///` comment lines verbatim — one prefixed line
// per source line of the merged doc comment (Comment.Text carries
// the lines joined by "\n").
func writeDoc(w *strings.Builder, c *syntax.Comment) {
	if c == nil {
		return
	}
	for line := range strings.SplitSeq(c.Text, "\n") {
		w.WriteString("///")
		w.WriteString(line)
		w.WriteByte('\n')
	}
}
