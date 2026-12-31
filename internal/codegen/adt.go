package codegen

import (
	"sort"
	"strconv"
	"strings"

	"github.com/podhmo/gom/internal/core"
	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/types"
)

// This file collects the concrete generic-ADT instantiations a
// compilation unit knows and emits constructor metadata for them.
// Schema metadata is emitted with each sum declaration; these uses
// are the instantiation overlay that Go reflection cannot derive at
// runtime.

type adtOwnerInfo struct {
	typeParams []*types.Var
	sum        *core.TSum
}

type adtCtorUse struct {
	sym    *resolve.Symbol
	fields []core.TField
}

type adtInstantiation struct {
	con   *types.Con
	ctors map[string]*adtCtorUse
}

type adtUseScan struct {
	owners map[string]*adtOwnerInfo
	localT map[string]bool
	uses   map[string]*adtInstantiation
}

// scanADTUses finds production-side concrete instantiations. Test
// declarations are skipped so test-only usage does not add production
// binary or initialization cost.
func (g *gen) scanADTUses(f *core.File) *adtUseScan {
	return scanADTUses(f, g.localT)
}

func scanADTUses(f *core.File, localT map[string]bool) *adtUseScan {
	s := &adtUseScan{
		owners: map[string]*adtOwnerInfo{},
		localT: localT,
		uses:   map[string]*adtInstantiation{},
	}
	for _, d := range f.Decls {
		if td, ok := d.(*core.TypeDecl); ok {
			if sum, ok := td.Body.(*core.TSum); ok {
				s.owners[adtOwnerKeyOf(td.Sym.Name, "")] = &adtOwnerInfo{typeParams: td.TypeParams, sum: sum}
			}
		}
	}
	if u := f.Unit; u != nil {
		for name, variants := range u.Sums {
			if _, ok := s.owners[adtOwnerKeyOf(name, "")]; ok {
				continue
			}
			s.owners[adtOwnerKeyOf(name, "")] = adtOwnerInfoOfVariants(variants)
		}
		for key, variants := range u.ForeignSums {
			if _, ok := s.owners[key]; ok {
				continue
			}
			s.owners[key] = adtOwnerInfoOfVariants(variants)
		}
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *core.TypeDecl:
			s.scanTypeBody(d.Body)
		case *core.FuncDecl:
			if testOnlyDecl(d) {
				continue
			}
			s.scanFunc(d.Fn)
		case *core.VarDecl:
			if testOnlyDecl(d) {
				continue
			}
			s.scanBody(d.Body)
		case *core.TestDecl:
			// Test-only construction must not affect production output.
		default:
			panic("unreachable")
		}
	}
	return s
}

func adtOwnerInfoOfVariants(variants []core.UnitVariant) *adtOwnerInfo {
	sum := &core.TSum{Variants: make([]core.TVariant, len(variants))}
	var tparams []*types.Var
	for i, v := range variants {
		sum.Variants[i] = core.TVariant{Sym: v.Sym, Fields: append([]core.TField(nil), v.Fields...)}
		if tparams == nil {
			tparams = v.TypeParams
		}
	}
	return &adtOwnerInfo{typeParams: tparams, sum: sum}
}

func adtOwnerKeyOf(name, qual string) string { return qual + "\x00" + name }

func adtOwnerKey(c *types.Con) string { return adtOwnerKeyOf(c.Name, c.Qual) }

func adtUseKey(c *types.Con) string { return adtOwnerKey(c) + "\x00" + c.String() }

func adtConcrete(c *types.Con) bool {
	return len(c.Args) > 0 && len(types.FreeVars(c)) == 0
}

func (s *adtUseScan) scanTypeBody(b core.TypeBody) {
	switch b := b.(type) {
	case *core.TSum:
		for i := range b.Variants {
			for j := range b.Variants[i].Fields {
				s.scanType(b.Variants[i].Fields[j].Type)
			}
		}
	case *core.TRecord:
		for i := range b.Fields {
			s.scanType(b.Fields[i].Type)
		}
	case *core.TAlias:
		s.scanType(b.Type)
	case *core.TAbstract:
	default:
		panic("unreachable")
	}
}

func (s *adtUseScan) scanFunc(fn *core.Func) {
	if fn == nil {
		return
	}
	for _, p := range fn.Params {
		s.scanBind(p)
	}
	s.scanBody(fn.Body)
}

func (s *adtUseScan) scanBind(b *core.Bind) {
	// Binder types are inference artifacts here. Type-declaration
	// fields are the type-driven registration surface; everything else
	// comes from an actual constructor use.
}

func (s *adtUseScan) scanBody(b *core.Body) {
	if b == nil {
		return
	}
	for _, l := range b.Lets {
		if l == nil {
			continue
		}
		s.scanBind(l.Name)
		s.scanExpr(l.X)
	}
	s.scanExpr(b.Tail)
}

func (s *adtUseScan) scanExpr(e core.Expr) {
	if e == nil {
		return
	}
	switch e := e.(type) {
	case *core.CtorApp:
		s.scanCtorApp(e)
	case *core.CtorRef:
		s.scanCtorRef(e)
	case *core.Closure:
		s.scanFunc(e.Fn)
	case *core.GoFunc:
		for _, p := range e.Params {
			s.scanBind(p)
		}
		for _, in := range e.In {
			s.scanExpr(in)
		}
	case *core.Uncurry:
		s.scanExpr(e.X)
	case *core.If:
		s.scanBody(e.Then)
		s.scanBody(e.Else)
	case *core.Match:
		s.scanDTree(e.Tree)
	case *core.SelectExpr:
		for _, a := range e.Arms {
			s.scanSelArm(a)
		}
	case *core.Spawn:
		s.scanBody(e.Body)
	case *core.ForRange:
		s.scanBind(e.Elem)
		s.scanBody(e.Body)
	case *core.Var, *core.Lit, *core.FuncRef, *core.GoFuncRef, *core.FieldGet,
		*core.CallDirect, *core.CallFunc, *core.CallGo, *core.CallBuiltin,
		*core.Unary, *core.Binary, *core.Equal, *core.FieldSet, *core.Defer,
		*core.TupleNew, *core.ListNew, *core.RecordNew, *core.RecordUpdate,
		*core.TailCall, *core.EscapeResult, *core.EscapeCall, *core.ResultFromGo,
		*core.OptionFromGo, *core.TupleFromGo, *core.ErrorFromGo, *core.Conv,
		*core.TryAs:
		// ANF operands are atoms; constructor construction appears at
		// expression positions handled above, not nested inside them.
	default:
		panic("unreachable")
	}
}

func (s *adtUseScan) scanSelArm(a core.SelArm) {
	switch a := a.(type) {
	case *core.SelRecv:
		s.scanBind(a.Bind)
		s.scanBody(a.Body)
	case *core.SelSend:
		s.scanBody(a.Body)
	case *core.SelDefault:
		s.scanBody(a.Body)
	default:
		panic("unreachable")
	}
}

func (s *adtUseScan) scanDTree(t core.DTree) {
	if t == nil {
		return
	}
	switch t := t.(type) {
	case *core.DLeaf:
		s.scanBody(t.Body)
	case *core.DGuard:
		s.scanDTree(t.Then)
		s.scanDTree(t.Else)
	case *core.DSwitch:
		for _, c := range t.Cases {
			for _, b := range c.Binds {
				s.scanBind(b)
			}
			s.scanBody(c.Body)
		}
		s.scanDTree(t.Default)
	case *core.DPanic:
	default:
		panic("unreachable")
	}
}

// scanType records concrete constructor applications of generic ADTs
// occurring anywhere inside t. Only local declarations and builtin
// Option know their whole constructor family from the type alone;
// foreign ADTs are covered by constructor-use nodes.
func (s *adtUseScan) scanType(t types.Type) {
	t = types.Chase(t)
	switch t := t.(type) {
	case nil:
	case *types.Var, *types.Meta:
	case *types.Con:
		s.scanCon(t)
	case *types.Func:
		for _, p := range t.Params {
			s.scanType(p.Type)
		}
		s.scanType(t.Ret)
	case *types.Tuple:
		for _, e := range t.Elems {
			s.scanType(e)
		}
	case *types.Go:
		for _, a := range t.Args {
			s.scanType(a)
		}
	default:
		panic("unreachable")
	}
}

func (s *adtUseScan) scanCon(c *types.Con) {
	for _, a := range c.Args {
		s.scanType(a)
	}
	if !adtConcrete(c) || isBuiltinResultCon(c, s.localT) {
		return
	}
	if owner := s.owners[adtOwnerKey(c)]; owner != nil {
		inst := s.ensureInstantiation(c)
		sub := types.Subst{}
		for i, tp := range owner.typeParams {
			if i < len(c.Args) && tp != nil {
				sub[tp.ID] = c.Args[i]
			}
		}
		for i := range owner.sum.Variants {
			v := &owner.sum.Variants[i]
			fields := make([]core.TField, len(v.Fields))
			for j, f := range v.Fields {
				fields[j] = f
				fields[j].Type = sub.Apply(f.Type)
			}
			inst.addCtor(v.Sym, fields)
		}
		return
	}
	if c.Qual == "" && c.Name == "Option" && !s.localT["Option"] {
		inst := s.ensureInstantiation(c)
		inst.addCtor(&resolve.Symbol{Name: "Some", Kind: resolve.KindCtor}, []core.TField{{Index: 0, Type: c.Args[0]}})
		inst.addCtor(&resolve.Symbol{Name: "None", Kind: resolve.KindCtor}, nil)
	}
}

func (s *adtUseScan) scanCtorApp(e *core.CtorApp) {
	c, ok := types.Chase(e.Type()).(*types.Con)
	if !ok || !adtConcrete(c) || isBuiltinResultCon(c, s.localT) {
		return
	}
	s.scanCon(c)
	fields := append([]core.TField(nil), e.Fields...)
	if len(fields) != len(e.Args) {
		fields = make([]core.TField, len(e.Args))
		for i, a := range e.Args {
			fields[i] = core.TField{Index: i, Type: a.Type()}
		}
	}
	s.ensureInstantiation(c).addCtor(e.Ctor, fields)
}

func (s *adtUseScan) scanCtorRef(e *core.CtorRef) {
	fn, ok := types.Chase(e.Type()).(*types.Func)
	if !ok {
		return
	}
	c, ok := types.Chase(fn.Ret).(*types.Con)
	if !ok || !adtConcrete(c) || isBuiltinResultCon(c, s.localT) {
		return
	}
	s.scanCon(c)
	fields := append([]core.TField(nil), e.Fields...)
	if len(fields) != len(fn.Params) {
		fields = make([]core.TField, len(fn.Params))
		for i, p := range fn.Params {
			fields[i] = core.TField{Index: i, Type: p.Type}
		}
	}
	s.ensureInstantiation(c).addCtor(e.Sym, fields)
}

func (s *adtUseScan) ensureInstantiation(c *types.Con) *adtInstantiation {
	key := adtUseKey(c)
	inst := s.uses[key]
	if inst == nil {
		inst = &adtInstantiation{con: c, ctors: map[string]*adtCtorUse{}}
		s.uses[key] = inst
	}
	return inst
}

func (i *adtInstantiation) addCtor(sym *resolve.Symbol, fields []core.TField) {
	if sym == nil {
		return
	}
	if _, ok := i.ctors[sym.Name]; !ok {
		i.ctors[sym.Name] = &adtCtorUse{sym: sym, fields: fields}
	}
}

// adtConstructorRegistrations emits one blank package-level
// registration per concrete instantiation. These are deliberately not
// part of schema registration: only uses the compiling package knows
// pay for their closures.
func (g *gen) adtConstructorRegistrations(scan *adtUseScan) {
	if scan == nil || len(scan.uses) == 0 {
		return
	}
	keys := make([]string, 0, len(scan.uses))
	for key := range scan.uses {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		inst := scan.uses[key]
		ctors := make([]string, 0, len(inst.ctors))
		for name := range inst.ctors {
			ctors = append(ctors, name)
		}
		sort.Strings(ctors)
		parts := make([]string, 0, len(ctors))
		for _, name := range ctors {
			if part, ok := g.adtConstructorRegistration(inst.con, inst.ctors[name]); ok {
				parts = append(parts, part)
			}
		}
		if len(parts) == 0 {
			continue
		}
		owner := g.exprString(g.goType(inst.con))
		var call strings.Builder
		call.WriteString("var _ = " + g.pkgQual(rtPath) + "RegisterADTConstructors(\n")
		call.WriteString(g.pkgQual(rtPath) + "TypeOf[" + owner + "](),\n")
		call.WriteString(strings.Join(parts, ",\n"))
		call.WriteString(",\n)")
		g.raw(call.String())
		g.nl()
		g.nl()
	}
}

func (g *gen) adtConstructorRegistration(owner *types.Con, use *adtCtorUse) (string, bool) {
	vtype := g.exprString(g.ctorGoType(use.sym, owner))
	for i := range use.fields {
		if use.fields[i].Type == nil || len(types.FreeVars(use.fields[i].Type)) != 0 {
			return "", false
		}
	}
	var out strings.Builder
	out.WriteString(g.pkgQual(rtPath) + "ADTConstructor{\n")
	out.WriteString("Name: " + strconv.Quote(use.sym.Name) + ",\n")
	out.WriteString("Type: " + g.pkgQual(rtPath) + "TypeOf[" + vtype + "](),\n")
	if len(use.fields) > 0 {
		names := make([]string, len(use.fields))
		for i := range use.fields {
			names[i] = adtFieldSchema(&use.fields[i])
		}
		out.WriteString("Fields: []" + g.pkgQual(rtPath) + "ADTFieldSchema{\n")
		out.WriteString(strings.Join(names, ",\n"))
		out.WriteString(",\n},\n")
	}
	out.WriteString("Construct: " + g.adtConstructionClosure(vtype, use.fields) + ",\n")
	out.WriteString("}")
	return out.String(), true
}

// UnitADTOverlay is the package-unit aggregate of concrete generic-ADT
// constructor metadata uses. The scan type is opaque to callers outside
// codegen; build computes it once after lowering every member and hands
// it to the single file chosen to emit the overlay.
type UnitADTOverlay struct {
	scan *adtUseScan
}

// ScanUnitADTOverlay merges the production-side ADT constructor uses of
// one package unit. Test-only files do not contribute production binary
// or initialization cost.
func ScanUnitADTOverlay(files []*core.File) *UnitADTOverlay {
	localT := map[string]bool{}
	for _, f := range files {
		if f == nil {
			continue
		}
		for _, d := range f.Decls {
			if td, ok := d.(*core.TypeDecl); ok && td.Sym != nil {
				localT[td.Sym.Name] = true
			}
		}
		if f.Unit != nil {
			for name := range f.Unit.Types {
				localT[name] = true
			}
		}
	}
	merged := &adtUseScan{
		owners: map[string]*adtOwnerInfo{},
		localT: localT,
		uses:   map[string]*adtInstantiation{},
	}
	for _, f := range files {
		if f == nil || f.TestOnlyFile {
			continue
		}
		s := scanADTUses(f, localT)
		for key, inst := range s.uses {
			dst := merged.ensureInstantiation(inst.con)
			// ensureInstantiation keys by owner plus concrete type string;
			// use the scan's key only for deterministic lookup of identical
			// instantiations. The constructor tables then merge by name.
			if existing := merged.uses[key]; existing != nil {
				dst = existing
			}
			for name, use := range inst.ctors {
				if _, ok := dst.ctors[name]; !ok {
					dst.ctors[name] = use
				}
			}
		}
	}
	return &UnitADTOverlay{scan: merged}
}
