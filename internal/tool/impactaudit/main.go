package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/podhmo/gom/internal/build"
	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/goimport"
	"github.com/podhmo/gom/internal/gomimport"
	"github.com/podhmo/gom/internal/iface"
	"github.com/podhmo/gom/internal/lower"
	"github.com/podhmo/gom/internal/resolve"
	gomstd "github.com/podhmo/gom/internal/stdlib"
	"github.com/podhmo/gom/internal/syntax"
)

type config struct {
	target       string
	targetDir    string
	hypothetical string
	consumers    []string
}

type targetReport struct {
	Package   string `json:"package"`
	Dir       string `json:"dir"`
	Interface string `json:"interface"`
}

type hypotheticalReport struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

type scopeReport struct {
	Kind              string   `json:"kind"`
	Inputs            []string `json:"inputs"`
	Packages          []string `json:"packages"`
	ExternalConsumers string   `json:"external_consumers"`
}

type summaryReport struct {
	Consumers      int `json:"consumers"`
	BaselineFailed int `json:"baseline_failed"`
	Affected       int `json:"affected"`
	Unchanged      int `json:"unchanged"`
	Unchecked      int `json:"unchecked"`
}

type diagnosticReport struct {
	File     string         `json:"file,omitempty"`
	Line     int            `json:"line,omitempty"`
	Col      int            `json:"col,omitempty"`
	Severity string         `json:"severity"`
	Code     string         `json:"code"`
	Message  string         `json:"message"`
	Data     map[string]any `json:"data,omitempty"`
}

type findingReport struct {
	diagnosticReport
	Package        string `json:"package"`
	Classification string `json:"classification"`
	Confidence     string `json:"confidence"`
}

type report struct {
	Schema               string             `json:"schema"`
	Target               targetReport       `json:"target"`
	Hypothetical         hypotheticalReport `json:"hypothetical"`
	Scope                scopeReport        `json:"scope"`
	Summary              summaryReport      `json:"summary"`
	InterfaceDiagnostics []diagnosticReport `json:"interface_diagnostics,omitempty"`
	Findings             []findingReport    `json:"findings"`
	Limitations          []string           `json:"limitations"`
}

type sourceFile struct {
	path string
	src  []byte
}

type consumerPackage struct {
	dir         string
	path        string
	files       []sourceFile
	reportFiles map[string]bool
	imports     map[string]map[string]string
}

type targetMeta struct {
	members      map[string]bool
	constructors map[string]bool
	types        map[string]bool
}

func main() {
	target := flag.String("target", "", "target Gom package import path")
	targetDir := flag.String("target-dir", "", "directory containing the target package's baseline .gomi")
	hypothetical := flag.String("hypothetical", "", "edited hypothetical .gomi file")
	flag.Parse()
	if *target == "" || *targetDir == "" || *hypothetical == "" || flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: impactaudit -target IMPORTPATH -target-dir DIR -hypothetical FILE consumer FILE|DIR [...]")
		os.Exit(2)
	}
	rep, err := analyze(config{target: *target, targetDir: *targetDir, hypothetical: *hypothetical, consumers: flag.Args()})
	if err != nil {
		fmt.Fprintln(os.Stderr, "impactaudit:", err)
		os.Exit(2)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rep); err != nil {
		fmt.Fprintln(os.Stderr, "impactaudit:", err)
		os.Exit(2)
	}
}

func analyze(cfg config) (report, error) {
	target := gomimport.CanonicalPath(cfg.target)
	targetDir, err := filepath.Abs(cfg.targetDir)
	if err != nil {
		return report{}, err
	}
	targetDir = filepath.Clean(targetDir)
	if got, ok := importPathOfDir(targetDir); ok && got != target {
		return report{}, fmt.Errorf("target %q does not match %s import path %q", target, targetDir, got)
	}
	ifacePath, ifaceSrc, err := readOneInterface(targetDir)
	if err != nil {
		return report{}, err
	}
	meta, err := scanTargetMeta(ifaceSrc, ifacePath)
	if err != nil {
		return report{}, err
	}
	hypoSrc, err := os.ReadFile(cfg.hypothetical)
	if err != nil {
		return report{}, err
	}
	pkgs, err := loadConsumers(cfg.consumers)
	if err != nil {
		return report{}, err
	}

	resolverSrcs := map[string][]byte{cfg.hypothetical: hypoSrc, ifacePath: ifaceSrc}
	for _, pkg := range pkgs {
		for _, f := range pkg.files {
			resolverSrcs[f.path] = f.src
		}
	}
	resolver := fallbackResolver(resolverSrcs)

	rep := report{
		Schema: "gom.impact.v1",
		Target: targetReport{Package: target, Dir: targetDir, Interface: ifacePath},
		Hypothetical: hypotheticalReport{
			Path:   cfg.hypothetical,
			Status: "valid",
		},
		Scope: scopeReport{
			Kind:              "explicit",
			Inputs:            append([]string{}, cfg.consumers...),
			ExternalConsumers: "unknown",
		},
		Findings: []findingReport{},
		Limitations: []string{
			"unchanged means no new type errors in the observed scope, not a compatibility proof",
			"external consumers, handwritten Go consumers, runtime behavior, and complete interface-satisfaction classification are outside this report",
		},
	}
	for _, pkg := range pkgs {
		rep.Scope.Packages = append(rep.Scope.Packages, pkg.path)
	}
	rep.Summary.Consumers = len(pkgs)

	ifaceDiags, err := compileInterface(cfg.hypothetical, hypoSrc, targetDir)
	if err != nil {
		return report{}, err
	}
	for _, d := range sortedDiagnostics(ifaceDiags) {
		rep.InterfaceDiagnostics = append(rep.InterfaceDiagnostics, diagnosticOf(d, resolver))
	}
	if ifaceDiags.HasError() {
		rep.Hypothetical.Status = "invalid"
		rep.Summary.Unchecked = len(pkgs)
		return rep, nil
	}

	for _, pkg := range pkgs {
		base, err := compileConsumer(pkg, nil)
		if err != nil {
			return report{}, err
		}
		if base.HasError() {
			rep.Summary.BaselineFailed++
			continue
		}
		mutated, err := compileConsumer(pkg, &gomiOverlay{target: target, path: cfg.hypothetical, src: hypoSrc})
		if err != nil {
			return report{}, err
		}
		newDiags := diffDiagnostics(sortedDiagnostics(consumerDiagnostics(base, pkg)), sortedDiagnostics(consumerDiagnostics(mutated, pkg)))
		if len(newDiags) == 0 {
			rep.Summary.Unchanged++
			continue
		}
		rep.Summary.Affected++
		for _, d := range newDiags {
			class, confidence := classify(d, meta, pkg, target)
			rep.Findings = append(rep.Findings, findingReport{
				diagnosticReport: diagnosticOf(d, resolver),
				Package:          pkg.path,
				Classification:   class,
				Confidence:       confidence,
			})
		}
	}
	return rep, nil
}

type gomiOverlay struct {
	target string
	path   string
	src    []byte
}

func (o *gomiOverlay) hook(path string) (string, []byte, bool) {
	if path != o.target {
		return "", nil, false
	}
	return o.path, o.src, true
}

func compileOptions(dir string, overlay *gomiOverlay) *build.Options {
	gl := goimport.New(&goimport.Config{Dir: dir})
	mods := map[string]map[string]*resolve.Symbol{}
	gc := &gomimport.Config{Dir: dir, Go: gl, Sigs: gl, Modules: mods}
	if overlay != nil {
		gc.OverlayGomi = overlay.hook
	}
	ml := gomimport.New(gc)
	return gomstd.Apply(&build.Options{
		Loader:            ml,
		Sigs:              ml,
		Modules:           mods,
		ImportableModules: gomimport.StdlibModulePaths(),
		Lower:             &lower.Env{GoSig: gl.GoSigOf, Types: ml, FuncArity: ml.ArityOf, FuncType: ml.FuncTypeOf, FuncNOfNamed: ml.FuncNOfNamed, CollectionOfNamed: ml.CollectionOfNamed, GoUnderlyingSliceOrArrayPtr: gl.GoUnderlyingIsSliceOrArrayPtr, GoUnderlyingKind: gl.GoUnderlyingKind},
		Exports:           iface.ExportNames,
		AbstractTypes:     iface.AbstractNames,
		SelfImportPath:    ml.EntryPath(),
		CheckOnly:         true,
	})
}

func compileInterface(path string, src []byte, targetDir string) (diag.List, error) {
	r, err := build.Compile(build.Input{Path: path, Src: src, Interface: true}, compileOptions(targetDir, nil))
	if err != nil {
		return nil, err
	}
	return r.Diagnostics, nil
}

func compileConsumer(pkg consumerPackage, overlay *gomiOverlay) (diag.List, error) {
	ins := make([]build.Input, len(pkg.files))
	for i, f := range pkg.files {
		ins[i] = build.Input{Path: f.path, Src: f.src}
	}
	rs, err := build.CompileFiles(ins, compileOptions(pkg.dir, overlay))
	if err != nil {
		return nil, err
	}
	var out diag.List
	for _, r := range rs {
		out = append(out, r.Diagnostics...)
	}
	out.Sort()
	return out, nil
}

func readOneInterface(dir string) (string, []byte, error) {
	ms, err := filepath.Glob(filepath.Join(dir, "*.gomi"))
	if err != nil {
		return "", nil, err
	}
	if len(ms) != 1 {
		return "", nil, fmt.Errorf("%s must contain exactly one .gomi, found %d", dir, len(ms))
	}
	src, err := os.ReadFile(ms[0])
	if err != nil {
		return "", nil, err
	}
	return filepath.Clean(ms[0]), src, nil
}

func scanTargetMeta(src []byte, path string) (targetMeta, error) {
	f, diags := syntax.ParseInterface(src, path)
	if diags.HasError() || f == nil {
		return targetMeta{}, fmt.Errorf("baseline interface %s does not parse", path)
	}
	out := targetMeta{members: map[string]bool{}, constructors: map[string]bool{}, types: map[string]bool{}}
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *syntax.FnDecl:
			if d.Name != nil {
				out.members[d.Name.Name] = true
			}
		case *syntax.LetDecl:
			if v, ok := d.Pat.(*syntax.VarPat); ok && v.Name != nil {
				out.members[v.Name.Name] = true
			}
		case *syntax.TypeDecl:
			if d.Name == nil {
				continue
			}
			out.members[d.Name.Name] = true
			out.types[d.Name.Name] = true
			if sum, ok := d.Body.(*syntax.SumBody); ok {
				for _, v := range sum.Variants {
					if v.Name != nil {
						out.constructors[v.Name.Name] = true
					}
				}
			}
		case *syntax.ImportDecl, *syntax.TestDecl, *syntax.ExternDecl:
		default:
			panic("unreachable")
		}
	}
	return out, nil
}

func loadConsumers(inputs []string) ([]consumerPackage, error) {
	type selection struct {
		all   bool
		files map[string]bool
	}
	selections := map[string]*selection{}
	for _, input := range inputs {
		st, err := os.Stat(input)
		if err != nil {
			return nil, err
		}
		dir := input
		selectedFile := ""
		if !st.IsDir() {
			if !strings.HasSuffix(input, ".gom") {
				return nil, fmt.Errorf("consumer file %s is not a .gom file", input)
			}
			absFile, err := filepath.Abs(input)
			if err != nil {
				return nil, err
			}
			selectedFile = filepath.Clean(absFile)
			dir = filepath.Dir(selectedFile)
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		abs = filepath.Clean(abs)
		sel := selections[abs]
		if sel == nil {
			sel = &selection{files: map[string]bool{}}
			selections[abs] = sel
		}
		if selectedFile == "" {
			sel.all = true
		} else {
			sel.files[selectedFile] = true
		}
	}
	ordered := make([]string, 0, len(selections))
	for dir := range selections {
		ordered = append(ordered, dir)
	}
	sort.Strings(ordered)
	out := make([]consumerPackage, 0, len(ordered))
	for _, dir := range ordered {
		ms, err := filepath.Glob(filepath.Join(dir, "*.gom"))
		if err != nil {
			return nil, err
		}
		sort.Strings(ms)
		if len(ms) == 0 {
			return nil, fmt.Errorf("consumer directory %s has no direct .gom files", dir)
		}
		pkg := consumerPackage{dir: dir, reportFiles: map[string]bool{}, imports: map[string]map[string]string{}}
		if path, ok := importPathOfDir(dir); ok {
			pkg.path = path
		} else {
			pkg.path = dir
		}
		sel := selections[dir]
		for _, path := range ms {
			src, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			path = filepath.Clean(path)
			pkg.files = append(pkg.files, sourceFile{path: path, src: src})
			pkg.imports[path] = scanImportBindings(src, path)
			if sel.all || sel.files[path] {
				pkg.reportFiles[path] = true
			}
		}
		out = append(out, pkg)
	}
	return out, nil
}

func scanImportBindings(src []byte, path string) map[string]string {
	out := map[string]string{}
	f, diags := syntax.Parse(src, path)
	if f == nil || diags.HasError() {
		return out
	}
	for _, decl := range f.Decls {
		imp, ok := decl.(*syntax.ImportDecl)
		if !ok || imp.Go || imp.Name == nil {
			continue
		}
		out[imp.Name.Name] = gomimport.CanonicalPath(imp.Path)
	}
	return out
}

func consumerDiagnostics(in diag.List, pkg consumerPackage) diag.List {
	files := pkg.reportFiles
	var out diag.List
	for _, d := range in {
		if d.Span.IsZero() || files[d.Span.File] {
			out = append(out, d)
		}
	}
	return out
}

func sortedDiagnostics(in diag.List) diag.List {
	out := append(diag.List{}, in...)
	out.Sort()
	return out
}

func diffDiagnostics(baseline, mutated []diag.Diagnostic) []diag.Diagnostic {
	remaining := map[string]int{}
	for _, d := range baseline {
		remaining[diagnosticKey(d)]++
	}
	var out []diag.Diagnostic
	for _, d := range mutated {
		key := diagnosticKey(d)
		if remaining[key] > 0 {
			remaining[key]--
			continue
		}
		out = append(out, d)
	}
	return out
}

func diagnosticKey(d diag.Diagnostic) string {
	payload := struct {
		Severity string
		Code     string
		Message  string
		Span     diag.Span
		Data     string
		Labels   string
		Details  string
		Notes    string
	}{
		Severity: d.Severity.String(),
		Code:     string(d.Code),
		Message:  d.Message,
		Span:     d.Span,
		Data:     stableJSON(d.Data),
		Labels:   stableJSON(d.Labels),
		Details:  stableJSON(d.Details),
		Notes:    stableJSON(d.Notes),
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return fmt.Sprintf("%#v", payload)
	}
	return string(b)
}

func stableJSON(v any) string {
	b, err := json.Marshal(jsonable(v))
	if err != nil {
		return fmt.Sprintf("%#v", v)
	}
	return string(b)
}

func classify(d diag.Diagnostic, meta targetMeta, pkg consumerPackage, target string) (string, string) {
	switch string(d.Code) {
	case "E0201":
		name, _ := d.Data["name"].(string)
		in, _ := d.Data["in"].(string)
		if bindings := pkg.imports[d.Span.File]; bindings[in] != target {
			return "unclassified", "unknown"
		}
		if meta.constructors[name] {
			return "constructor-use", "high"
		}
		if meta.members[name] {
			return "direct-member-use", "high"
		}
	case "E0401":
		for _, key := range []string{"type", "actual", "expected"} {
			value, _ := d.Data[key].(string)
			for typ := range meta.types {
				if value == target+"."+typ {
					return "representation-use", "medium"
				}
			}
		}
	}
	return "unclassified", "unknown"
}

func diagnosticOf(d diag.Diagnostic, resolver diag.Resolver) diagnosticReport {
	out := diagnosticReport{
		Severity: d.Severity.String(),
		Code:     string(d.Code),
		Message:  d.Message,
	}
	if len(d.Data) != 0 {
		if data, ok := jsonable(d.Data).(map[string]any); ok {
			out.Data = data
		}
	}
	if !d.Span.IsZero() {
		out.File = d.Span.File
		if sp, err := diag.ResolveSpan(resolver, d.Span); err == nil {
			out.Line = sp.Start.Line
			out.Col = sp.Start.Col
		}
	}
	return out
}

func jsonable(v any) any {
	switch x := v.(type) {
	case nil, string, bool:
		return x
	case int:
		return x
	case int8, int16, int32, int64:
		return x
	case uint, uint8, uint16, uint32, uint64:
		return x
	case float32, float64:
		return x
	case []string:
		out := make([]any, len(x))
		for i, v := range x {
			out[i] = v
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, v := range x {
			out[i] = jsonable(v)
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for k, v := range x {
			out[k] = jsonable(v)
		}
		return out
	case map[string]string:
		out := map[string]any{}
		for k, v := range x {
			out[k] = v
		}
		return out
	default:
		return fmt.Sprint(v)
	}
}

func fallbackResolver(srcs map[string][]byte) diag.Resolver {
	mem := diag.NewMapResolver(srcs)
	return diag.ResolverFunc(func(file string) (*diag.LineIndex, error) {
		if li, err := mem.LineIndex(file); err == nil {
			return li, nil
		}
		src, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		return diag.NewLineIndex(src), nil
	})
}

func importPathOfDir(dir string) (string, bool) {
	modPath, modDir, ok := moduleOf(dir)
	if !ok {
		return "", false
	}
	rel, err := filepath.Rel(modDir, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	if rel == "." {
		return modPath, true
	}
	return modPath + "/" + filepath.ToSlash(rel), true
}

func moduleOf(dir string) (modPath, modDir string, ok bool) {
	d, err := filepath.Abs(dir)
	if err != nil {
		return "", "", false
	}
	for {
		b, err := os.ReadFile(filepath.Join(d, "go.mod"))
		if err == nil {
			for line := range strings.SplitSeq(string(b), "\n") {
				line, _, _ = strings.Cut(line, "//")
				if f := strings.Fields(line); len(f) >= 2 && f[0] == "module" {
					return f[1], d, true
				}
			}
			return "", "", false
		}
		if !os.IsNotExist(err) {
			return "", "", false
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", "", false
		}
		d = parent
	}
}
