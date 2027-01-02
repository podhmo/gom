package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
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
	hides        []string
	abstracts    []string
	batch        bool
	consumers    []string
	scanRoot     string
}

type targetReport struct {
	Package   string `json:"package"`
	Dir       string `json:"dir"`
	Interface string `json:"interface"`
}

type hypotheticalReport struct {
	Path      string           `json:"path"`
	Status    string           `json:"status"`
	Mutations []mutationReport `json:"mutations,omitempty"`
}

type skippedPackageReport struct {
	Package string `json:"package"`
	Dir     string `json:"dir"`
	Reason  string `json:"reason"`
}

type scopeReport struct {
	Kind              string                 `json:"kind"`
	Inputs            []string               `json:"inputs"`
	ScanRoot          string                 `json:"scan_root,omitempty"`
	Packages          []string               `json:"packages"`
	SkippedPackages   []skippedPackageReport `json:"skipped_packages,omitempty"`
	ExternalConsumers string                 `json:"external_consumers"`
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
	Schema               string              `json:"schema"`
	Target               targetReport        `json:"target"`
	Hypothetical         hypotheticalReport  `json:"hypothetical"`
	InterfaceDependents  map[string][]string `json:"interface_dependents,omitempty"`
	Scope                scopeReport         `json:"scope"`
	Summary              summaryReport       `json:"summary"`
	InterfaceDiagnostics []diagnosticReport  `json:"interface_diagnostics,omitempty"`
	Findings             []findingReport     `json:"findings"`
	Limitations          []string            `json:"limitations"`
}

type batchSummaryReport struct {
	Candidates       int `json:"candidates"`
	Simulated        int `json:"simulated"`
	InvalidInterface int `json:"invalid_interface"`
	Affected         int `json:"affected"`
	Unchanged        int `json:"unchanged"`
	Unobserved       int `json:"unobserved"`
	Errors           int `json:"errors"`
}

type batchCandidateReport struct {
	ID                  string         `json:"id"`
	Mutation            mutationReport `json:"mutation"`
	InterfaceDependents []string       `json:"interface_dependents,omitempty"`
	Status              string         `json:"status"`
	Summary             summaryReport  `json:"summary"`
	Impact              *report        `json:"impact,omitempty"`
	Error               string         `json:"error,omitempty"`
}

type batchReport struct {
	Schema      string                 `json:"schema"`
	Target      targetReport           `json:"target"`
	Scope       scopeReport            `json:"scope"`
	Summary     batchSummaryReport     `json:"summary"`
	Results     []batchCandidateReport `json:"results"`
	Limitations []string               `json:"limitations"`
}

type preparedAnalysis struct {
	cfg       config
	target    string
	targetDir string
	ifacePath string
	ifaceSrc  []byte
	meta      targetMeta
	pkgs      []consumerPackage
	skipped   []skippedPackageReport
	scanRoot  string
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

type stringListFlag []string

func (f *stringListFlag) String() string {
	return strings.Join(*f, ",")
}

func (f *stringListFlag) Set(v string) error {
	*f = append(*f, v)
	return nil
}

func main() {
	target := flag.String("target", "", "target Gom package import path (inferred from -target-dir when possible)")
	targetDir := flag.String("target-dir", "", "directory containing the target package's baseline .gomi")
	hypothetical := flag.String("hypothetical", "", "edited hypothetical .gomi file")
	var hides stringListFlag
	var abstracts stringListFlag
	flag.Var(&hides, "hide", "hide target member in a generated hypothetical (repeatable)")
	flag.Var(&abstracts, "abstract", "abstract target sum/record type in a generated hypothetical (repeatable)")
	batch := flag.Bool("batch", false, "simulate each baseline mutation candidate independently")
	scanRoot := flag.String("scan-root", "", "single-module root scanned for direct target consumers")
	flag.Parse()
	hasMutations := len(hides)+len(abstracts) != 0
	modes := 0
	if *hypothetical != "" {
		modes++
	}
	if hasMutations {
		modes++
	}
	if *batch {
		modes++
	}
	if modes != 1 || (*scanRoot == "" && flag.NArg() == 0) || (*scanRoot != "" && flag.NArg() != 0) {
		fmt.Fprintln(os.Stderr, "usage: impactaudit (-hypothetical FILE | [-hide IMPORTPATH.MEMBER]... [-abstract IMPORTPATH.TYPE]... | -batch) [-target IMPORTPATH] [-target-dir DIR] (consumer FILE|DIR [...] | -scan-root DIR)")
		os.Exit(2)
	}
	cfg := config{target: *target, targetDir: *targetDir, hypothetical: *hypothetical, hides: hides, abstracts: abstracts, batch: *batch, consumers: flag.Args(), scanRoot: *scanRoot}
	var out any
	var err error
	if *batch {
		out, err = analyzeBatch(cfg)
	} else {
		out, err = analyze(cfg)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "impactaudit:", err)
		os.Exit(2)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, "impactaudit:", err)
		os.Exit(2)
	}
}

func validateInputMode(cfg config) error {
	hasMutations := len(cfg.hides)+len(cfg.abstracts) != 0
	if cfg.batch {
		if cfg.hypothetical != "" || hasMutations {
			return fmt.Errorf("-batch cannot be combined with -hypothetical, -hide, or -abstract")
		}
		return nil
	}
	if cfg.hypothetical != "" && hasMutations {
		return fmt.Errorf("-hypothetical cannot be combined with -hide or -abstract")
	}
	if cfg.hypothetical == "" && !hasMutations {
		return fmt.Errorf("-hypothetical, -batch, or at least one mutation flag is required")
	}
	return nil
}

func prepareAnalysis(cfg config) (preparedAnalysis, error) {
	if err := validateInputMode(cfg); err != nil {
		return preparedAnalysis{}, err
	}
	target, targetDir, err := resolveTarget(cfg)
	if err != nil {
		return preparedAnalysis{}, err
	}
	ifacePath, ifaceSrc, err := readOneInterface(targetDir)
	if err != nil {
		return preparedAnalysis{}, err
	}
	meta, err := scanTargetMeta(ifaceSrc, ifacePath)
	if err != nil {
		return preparedAnalysis{}, err
	}
	out := preparedAnalysis{
		cfg:       cfg,
		target:    target,
		targetDir: targetDir,
		ifacePath: ifacePath,
		ifaceSrc:  ifaceSrc,
		meta:      meta,
	}
	if cfg.scanRoot != "" {
		if len(cfg.consumers) != 0 {
			return preparedAnalysis{}, fmt.Errorf("consumer FILE/DIR inputs cannot be combined with -scan-root")
		}
		out.pkgs, out.skipped, out.scanRoot, err = discoverConsumers(cfg.scanRoot, target, targetDir)
		if err != nil {
			return preparedAnalysis{}, err
		}
	} else {
		if len(cfg.consumers) == 0 {
			return preparedAnalysis{}, fmt.Errorf("consumer FILE/DIR input or -scan-root is required")
		}
		out.pkgs, err = loadConsumers(cfg.consumers)
		if err != nil {
			return preparedAnalysis{}, err
		}
	}
	return out, nil
}

func analyze(cfg config) (report, error) {
	in, err := prepareAnalysis(cfg)
	if err != nil {
		return report{}, err
	}
	if cfg.batch {
		return report{}, fmt.Errorf("batch analysis must use analyzeBatch")
	}
	hypoPath := cfg.hypothetical
	var hypoSrc []byte
	plan := mutationPlan{}
	hasMutations := len(cfg.hides)+len(cfg.abstracts) != 0
	if hasMutations {
		specs, err := parseMutationFlags(in.target, cfg.hides, cfg.abstracts)
		if err != nil {
			return report{}, err
		}
		hypoPath = "<generated-mutation>.gomi"
		hypoSrc, plan, err = generateMutatedInterface(in.ifaceSrc, in.ifacePath, in.target, specs)
		if err != nil {
			return report{}, err
		}
	} else {
		hypoSrc, err = os.ReadFile(cfg.hypothetical)
		if err != nil {
			return report{}, err
		}
	}
	return runImpactAnalysis(in, hypoPath, hypoSrc, plan, nil)
}

func analyzeBatch(cfg config) (batchReport, error) {
	in, err := prepareAnalysis(cfg)
	if err != nil {
		return batchReport{}, err
	}
	if !cfg.batch {
		return batchReport{}, fmt.Errorf("batch analysis requires -batch")
	}
	baselines := make([]diag.List, len(in.pkgs))
	for i, pkg := range in.pkgs {
		base, err := compileConsumer(pkg, nil)
		if err != nil {
			return batchReport{}, err
		}
		baselines[i] = base
	}
	candidates, err := mutationCandidates(in.ifaceSrc, in.ifacePath, in.target)
	if err != nil {
		return batchReport{}, err
	}
	scope, limitations := scopeAndLimitations(in, true)
	limitations = append(limitations,
		"batch results are independent single-candidate simulations from the baseline, not a proof that combined mutations are compatible",
		"batch simulation is serial and does not manage an artifact directory or choose a final public surface automatically")
	rep := batchReport{
		Schema:      "gom.impact.batch.v1",
		Target:      targetReport{Package: in.target, Dir: in.targetDir, Interface: in.ifacePath},
		Scope:       scope,
		Results:     []batchCandidateReport{},
		Limitations: limitations,
	}
	rep.Summary.Candidates = len(candidates)
	for _, candidate := range candidates {
		result := batchCandidateReport{
			ID: candidate.id(),
			Mutation: mutationReport{
				Op:      candidate.spec.Op,
				Package: candidate.spec.Package,
				Name:    candidate.spec.Name,
				Kind:    candidate.kind,
			},
		}
		hypoSrc, plan, err := generateMutatedInterface(in.ifaceSrc, in.ifacePath, in.target, []mutationSpec{candidate.spec})
		if err != nil {
			result.Status = "error"
			result.Error = err.Error()
		} else {
			impact, err := runImpactAnalysis(in, "<generated-mutation>.gomi", hypoSrc, plan, baselines)
			if err != nil {
				result.Status = "error"
				result.Error = err.Error()
			} else {
				result.Impact = &impact
				result.Summary = impact.Summary
				result.InterfaceDependents = plan.InterfaceDependents[candidate.spec.Name]
				result.Status = batchCandidateStatus(impact)
				rep.Summary.Simulated++
			}
		}
		switch result.Status {
		case "invalid-interface":
			rep.Summary.InvalidInterface++
		case "affected":
			rep.Summary.Affected++
		case "unchanged":
			rep.Summary.Unchanged++
		case "unobserved":
			rep.Summary.Unobserved++
		case "error":
			rep.Summary.Errors++
		default:
			panic("unreachable")
		}
		rep.Results = append(rep.Results, result)
	}
	return rep, nil
}

func batchCandidateStatus(rep report) string {
	if rep.Hypothetical.Status == "invalid" {
		return "invalid-interface"
	}
	if rep.Summary.Affected != 0 {
		return "affected"
	}
	if rep.Summary.Consumers-rep.Summary.BaselineFailed != 0 {
		return "unchanged"
	}
	return "unobserved"
}

func scopeAndLimitations(in preparedAnalysis, generatedMutation bool) (scopeReport, []string) {
	scope := scopeReport{
		Kind:              "explicit",
		Inputs:            append([]string{}, in.cfg.consumers...),
		Packages:          []string{},
		ExternalConsumers: "unknown",
	}
	for _, pkg := range in.pkgs {
		scope.Packages = append(scope.Packages, pkg.path)
	}
	limitations := []string{
		"unchanged means no new type errors in the observed scope, not a compatibility proof",
		"external consumers, handwritten Go consumers, runtime behavior, and complete interface-satisfaction classification are outside this report",
	}
	if generatedMutation {
		limitations = append(limitations, "generated mutations are minimal baseline .gomi rewrites; constructor/record-field hide, transparent alias abstraction, multi-binding let partial deletion, hand-edited hypothetical composition, and automatic dependency-closure hiding are outside this report")
	}
	if in.scanRoot != "" {
		scope.Kind = "scan-root"
		scope.Inputs = []string{in.cfg.scanRoot}
		scope.ScanRoot = in.scanRoot
		scope.SkippedPackages = in.skipped
		limitations = append(limitations,
			"scan-root discovery is limited to one Go module; nested modules, vendor trees, and go.work siblings are outside the observed scope",
			"scan-root discovery does not classify test-only consumers separately")
	}
	return scope, limitations
}

func runImpactAnalysis(in preparedAnalysis, hypoPath string, hypoSrc []byte, plan mutationPlan, baselines []diag.List) (report, error) {
	resolverSrcs := map[string][]byte{hypoPath: hypoSrc, in.ifacePath: in.ifaceSrc}
	for _, pkg := range in.pkgs {
		for _, f := range pkg.files {
			resolverSrcs[f.path] = f.src
		}
	}
	resolver := fallbackResolver(resolverSrcs)
	scope, limitations := scopeAndLimitations(in, len(plan.Mutations) != 0)
	rep := report{
		Schema: "gom.impact.v1",
		Target: targetReport{Package: in.target, Dir: in.targetDir, Interface: in.ifacePath},
		Hypothetical: hypotheticalReport{
			Path:      hypoPath,
			Status:    "valid",
			Mutations: plan.Mutations,
		},
		InterfaceDependents: plan.InterfaceDependents,
		Scope:               scope,
		Findings:            []findingReport{},
		Limitations:         limitations,
	}
	rep.Summary.Consumers = len(in.pkgs)

	ifaceDiags, err := compileInterface(hypoPath, hypoSrc, in.targetDir)
	if err != nil {
		return report{}, err
	}
	for _, d := range sortedDiagnostics(ifaceDiags) {
		rep.InterfaceDiagnostics = append(rep.InterfaceDiagnostics, diagnosticOf(d, resolver))
	}
	if ifaceDiags.HasError() {
		rep.Hypothetical.Status = "invalid"
		rep.Summary.Unchecked = len(in.pkgs)
		return rep, nil
	}

	for i, pkg := range in.pkgs {
		var base diag.List
		if baselines != nil {
			base = baselines[i]
		} else {
			base, err = compileConsumer(pkg, nil)
			if err != nil {
				return report{}, err
			}
		}
		if base.HasError() {
			rep.Summary.BaselineFailed++
			continue
		}
		mutated, err := compileConsumer(pkg, &gomiOverlay{target: in.target, path: hypoPath, src: hypoSrc})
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
			class, confidence := classify(d, in.meta, pkg, in.target)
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

func resolveTarget(cfg config) (string, string, error) {
	target := gomimport.CanonicalPath(cfg.target)
	targetDir := cfg.targetDir
	if targetDir == "" && cfg.scanRoot != "" && target != "" {
		if dir, ok := inferTargetDirFromScanRoot(cfg.scanRoot, target); ok {
			targetDir = dir
		}
	}
	if targetDir == "" && target == "" && cfg.scanRoot != "" {
		if dir, ok := inferTargetDirFromHypotheticalBasename(cfg.scanRoot, cfg.hypothetical); ok {
			targetDir = dir
		}
	}
	if targetDir == "" {
		return "", "", fmt.Errorf("target directory cannot be inferred; pass -target-dir, pass -target with -scan-root in the target's module, or use a hypothetical .gomi basename that is unique in the scan root")
	}
	abs, err := filepath.Abs(targetDir)
	if err != nil {
		return "", "", err
	}
	targetDir = filepath.Clean(abs)
	if target == "" {
		got, ok := importPathOfDir(targetDir)
		if !ok {
			return "", "", fmt.Errorf("target import path cannot be inferred from %s; pass -target and -target-dir explicitly", targetDir)
		}
		target = got
	}
	if got, ok := importPathOfDir(targetDir); ok && got != target {
		return "", "", fmt.Errorf("target %q does not match %s import path %q", target, targetDir, got)
	}
	return target, targetDir, nil
}

func inferTargetDirFromHypotheticalBasename(scanRoot, hypothetical string) (string, bool) {
	base := filepath.Base(hypothetical)
	if base == "." || !strings.HasSuffix(base, ".gomi") {
		return "", false
	}
	hypoAbs, err := filepath.Abs(hypothetical)
	if err != nil {
		return "", false
	}
	hypoAbs = filepath.Clean(hypoAbs)
	root, err := filepath.Abs(scanRoot)
	if err != nil {
		return "", false
	}
	_, modDir, ok := moduleOf(root)
	if !ok {
		return "", false
	}
	var matches []string
	walkErr := filepath.WalkDir(filepath.Clean(root), func(path string, ent fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ent.IsDir() {
			if filepath.Clean(path) != filepath.Clean(root) {
				name := ent.Name()
				if name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
					return filepath.SkipDir
				}
			}
			if filepath.Clean(path) != filepath.Clean(modDir) {
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if ent.Name() == base && filepath.Clean(path) != hypoAbs {
			matches = append(matches, filepath.Dir(path))
		}
		return nil
	})
	if walkErr != nil || len(matches) != 1 {
		return "", false
	}
	return filepath.Clean(matches[0]), true
}

func inferTargetDirFromScanRoot(scanRoot, target string) (string, bool) {
	modPath, modDir, ok := moduleOf(scanRoot)
	if !ok {
		return "", false
	}
	if target != modPath && !strings.HasPrefix(target, modPath+"/") {
		return "", false
	}
	rel := strings.TrimPrefix(target, modPath)
	rel = strings.TrimPrefix(rel, "/")
	candidate := modDir
	if rel != "" {
		candidate = filepath.Join(modDir, filepath.FromSlash(rel))
	}
	st, err := os.Stat(candidate)
	if err != nil || !st.IsDir() {
		return "", false
	}
	return filepath.Clean(candidate), true
}

func discoverConsumers(scanRoot, target, targetDir string) ([]consumerPackage, []skippedPackageReport, string, error) {
	abs, err := filepath.Abs(scanRoot)
	if err != nil {
		return nil, nil, "", err
	}
	root := filepath.Clean(abs)
	st, err := os.Stat(root)
	if err != nil {
		return nil, nil, "", err
	}
	if !st.IsDir() {
		return nil, nil, "", fmt.Errorf("scan root %s is not a directory", root)
	}
	_, modDir, ok := moduleOf(root)
	if !ok {
		return nil, nil, "", fmt.Errorf("scan root %s is not inside a single Go module", root)
	}
	dirs := map[string]bool{}
	walkErr := filepath.WalkDir(root, func(path string, ent fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ent.IsDir() {
			if path != root {
				name := ent.Name()
				if name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
					return filepath.SkipDir
				}
			}
			if filepath.Clean(path) != filepath.Clean(modDir) {
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return fmt.Errorf("scan root %s is limited to a single module: nested module %s", root, path)
				} else if !os.IsNotExist(err) {
					return err
				}
			}
			return nil
		}
		if strings.HasSuffix(ent.Name(), ".gom") {
			dirs[filepath.Dir(path)] = true
		}
		return nil
	})
	if walkErr != nil {
		return nil, nil, "", walkErr
	}
	ordered := make([]string, 0, len(dirs))
	for dir := range dirs {
		ordered = append(ordered, dir)
	}
	sort.Strings(ordered)
	var pkgs []consumerPackage
	var skipped []skippedPackageReport
	for _, dir := range ordered {
		if filepath.Clean(dir) == filepath.Clean(targetDir) {
			continue
		}
		one, err := loadConsumers([]string{dir})
		if err != nil {
			return nil, nil, "", err
		}
		pkg := one[0]
		direct := false
		for _, bindings := range pkg.imports {
			for _, path := range bindings {
				if path == target {
					direct = true
				}
			}
		}
		if direct {
			pkgs = append(pkgs, pkg)
		} else {
			skipped = append(skipped, skippedPackageReport{Package: pkg.path, Dir: pkg.dir, Reason: "no-direct-target-import"})
		}
	}
	return pkgs, skipped, root, nil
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
	f, _ := syntax.Parse(src, path)
	if f == nil {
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
