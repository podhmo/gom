package main

// This file holds the fix/explain/schema command bodies — the
// spec section 12 tooling commands beyond build/check/fmt. Like
// cli.go everything here stays a thin layer: the fix machinery is
// policy-free plumbing over internal/build results and the
// internal/diag edit model.

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/podhmo/gom/internal/diag"
	"github.com/podhmo/gom/internal/migrate"
)

// runFix implements `gom fix [-format F] [FILE|DIR ...]` (spec
// section 12): compile the inputs, apply every fix the diagnostics
// mark safe, rewrite the touched files, and report each applied fix
// as an "applied" message followed by the "summary" object.
//
// Application policy (decisions/gom-fix-explain-schema):
//   - only ApplicabilitySafe fixes apply — placeholder and unsafe
//     suggestions stay the user's call;
//   - a diagnostic's fixes are alternatives: the first safe one that
//     applies wins, at most one fix per diagnostic;
//   - a fix applies atomically — it is skipped when any of its edits
//     overlaps an already-applied edit or names a file that is not
//     among the inputs;
//   - the run is a single pass: fixes made visible by earlier edits
//     appear on the next `gom fix` run.
//
// The diagnostics the compilation produced are not part of fix's
// stream (the spec's kind table assigns fix only "applied" and
// "summary"), so a run that applied what it could exits 0 even when
// the source still has errors — `gom check` reports them.
func runFix(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fix", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of fix:

	gom fix [flags] [FILE|DIR ...]    apply the safe fixes diagnostics carry
	                        directories expand to direct source files;
	                        no arguments means the current directory

Flags:`)
		fs.PrintDefaults()
	}
	format := reportFormatFlag(fs)
	migration := fs.String("migration", "", "opt-in migration rewrite set to apply (only \"stdlib-labels\")")
	if err := fs.Parse(args); err != nil {
		return flagError(err)
	}
	warnInvalidReportFormatEnv(fs, stderr, fs.Name())
	if err := checkFormat(*format); err != nil {
		fmt.Fprintf(stderr, "gom fix: %v\n", err)
		return diag.ExitInternal
	}
	if *migration != "" && *migration != "stdlib-labels" {
		fmt.Fprintf(stderr, "gom fix: unknown migration %q (available: stdlib-labels)\n", *migration)
		return diag.ExitInternal
	}
	inPaths, err := expandInputs(fs.Args(), true)
	if err != nil {
		fmt.Fprintf(stderr, "gom fix: %v\n", err)
		return diag.ExitInternal
	}
	inputs, err := readInputs(inPaths)
	if err != nil {
		fmt.Fprintf(stderr, "gom fix: %v\n", err)
		return diag.ExitInternal
	}
	inputs = dedupeInputs(inputs)

	writeInputs := inputs
	resolveInputs, err := includeSiblingInputs(inputs)
	if err != nil {
		fmt.Fprintf(stderr, "gom fix: %v\n", err)
		return diag.ExitInternal
	}
	for i := range resolveInputs {
		resolveInputs[i].groupDir = filepath.Dir(inputKey(resolveInputs[i].path))
	}
	srcs := map[string][]byte{}
	for _, in := range resolveInputs {
		noteInputSource(srcs, in)
	}
	// The .gom files of one directory compile as one package unit —
	// fixes must see the same diagnostics `gom check` reports, so
	// they attach to the same shared scope (sibling references
	// resolve package-wide). File arguments therefore pull their
	// sibling .gom files into resolution, while inputSet below keeps
	// the write allowlist limited to the files the user named.
	results, _, err := compileInputs(resolveInputs, true, nil, "", nil)
	if err != nil {
		fmt.Fprintf(stderr, "gom fix: %v\n", err)
		return diag.ExitInternal
	}
	var diags diag.List
	for _, r := range results {
		diags = append(diags, r.Diagnostics...)
	}
	if *migration == "stdlib-labels" {
		diags = append(diags, migrate.StdlibLabelFixes(results, srcs)...)
	}
	// Apply in output order so the accepted set never depends on
	// collection order.
	diags.Sort()

	applied := planFixes(diags, inputSet(writeInputs))

	// Land the accepted edits, one write per touched file; summary
	// outputs are the files actually rewritten.
	rep := diag.Report{Files: inputNames(writeInputs)}
	var writeErrs []error
	written := map[string]bool{}
	for _, in := range writeInputs {
		writeKey := physicalInputKey(in.path)
		if written[writeKey] {
			continue
		}
		written[writeKey] = true
		var edits []diag.Edit
		for _, a := range applied {
			for _, e := range a.Edits {
				if physicalInputKey(e.Span.File) == physicalInputKey(in.path) {
					edits = append(edits, e)
				}
			}
		}
		if len(edits) == 0 {
			continue
		}
		out, err := diag.ApplyEdits(in.src, edits)
		if err != nil {
			// planFixes already validated bounds and overlap —
			// reaching this is a bug there.
			fmt.Fprintf(stderr, "gom fix: %s: %v\n", in.path, err)
			return diag.ExitInternal
		}
		if bytes.Equal(out, in.src) {
			continue
		}
		if err := os.WriteFile(in.path, out, 0o644); err != nil {
			writeErrs = append(writeErrs, fmt.Errorf("%s: %w", in.path, err))
			continue
		}
		rep.Outputs = append(rep.Outputs, in.path)
	}

	res := diag.NewMapResolver(srcs)
	if err := emitFixStream(stdout, *format, rep, applied, res); err != nil {
		fmt.Fprintf(stderr, "gom fix: %v\n", err)
		return diag.ExitInternal
	}
	for _, e := range writeErrs {
		fmt.Fprintf(stderr, "gom fix: cannot write output: %v\n", e)
	}
	if len(writeErrs) > 0 {
		return diag.ExitInternal
	}
	return rep.ExitCode()
}

// dedupeInputs keeps the first spelling of one lexical input path.
// Relative and absolute spellings of the same package member must not
// duplicate its diagnostics or fixes. Symlink aliases stay distinct here
// because gom treats them as separate package contexts; physical write
// identity is merged later.
func dedupeInputs(inputs []input) []input {
	seen := map[string]bool{}
	out := inputs[:0]
	for _, in := range inputs {
		key := inputKey(in.path)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, in)
	}
	return out
}

// includeSiblingInputs adds the direct sibling .gom files of explicit
// source inputs as auto inputs. They participate in package-unit name
// resolution but, because inputSet is built from the original inputs,
// are never rewrite targets. Interface files are their own scope and
// do not pull siblings.
func includeSiblingInputs(inputs []input) ([]input, error) {
	out := append([]input{}, inputs...)
	seen := map[string]bool{}
	for _, in := range inputs {
		seen[inputKey(in.path)] = true
	}
	for _, in := range inputs {
		if in.iface {
			continue
		}
		dir := filepath.Dir(filepath.Clean(in.path))
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		var matches []string
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".gom") {
				continue
			}
			matches = append(matches, filepath.Join(dir, entry.Name()))
		}
		sort.Strings(matches)
		for _, path := range matches {
			if st, err := os.Stat(path); err != nil || st.IsDir() {
				continue
			}
			clean := filepath.Clean(path)
			key := inputKey(clean)
			if seen[key] {
				continue
			}
			src, err := os.ReadFile(clean)
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", clean, err)
			}
			seen[key] = true
			out = append(out, input{path: clean, src: src, auto: true})
		}
	}
	return out, nil
}

// inputSet returns the set of input paths — the files gom fix is
// allowed to rewrite.
func inputSet(inputs []input) map[string]bool {
	s := make(map[string]bool, len(inputs))
	for _, in := range inputs {
		s[physicalInputKey(in.path)] = true
	}
	return s
}

// planFixes selects the fixes gom fix applies: the first safe fix of
// each diagnostic whose edits all stay inside the allowed files and
// do not overlap an already-accepted edit. Diagnostics are expected
// in output order (List.Sort) — the order fixes are considered in,
// which the accepted set depends on.
func planFixes(diags diag.List, files map[string]bool) []diag.Applied {
	taken := map[string][]diag.Span{} // file → accepted edit spans
	var applied []diag.Applied
	for _, d := range diags {
		for _, f := range d.Fixes {
			if f.Applicability != diag.ApplicabilitySafe || len(f.Edits) == 0 {
				continue
			}
			if !fixApplicable(f, files, taken) {
				continue
			}
			applied = append(applied,
				diag.Applied{Code: d.Code, Title: f.Title, Edits: f.Edits, Import: f.Import})
			for _, e := range f.Edits {
				key := inputKey(e.Span.File)
				taken[key] = append(taken[key], e.Span)
			}
			break // one fix per diagnostic
		}
	}
	return dedupeApplied(orderImportFixes(applied))
}

func dedupeApplied(applied []diag.Applied) []diag.Applied {
	seen := map[string]bool{}
	out := applied[:0]
	for _, a := range applied {
		var key strings.Builder
		key.WriteString(string(a.Code))
		key.WriteByte(0)
		key.WriteString(a.Title)
		for _, e := range a.Edits {
			key.WriteByte(0)
			key.WriteString(physicalInputKey(e.Span.File))
			key.WriteByte(0)
			key.WriteString(strconv.Itoa(e.Span.Start))
			key.WriteByte(0)
			key.WriteString(strconv.Itoa(e.Span.End))
			key.WriteByte(0)
			key.WriteString(e.Text)
		}
		if seen[key.String()] {
			continue
		}
		seen[key.String()] = true
		out = append(out, a)
	}
	return out
}

type importGroupKey struct {
	file       string
	start, end int
}

type importIdentity struct {
	path string
	go_  bool
	name string
}

// orderImportFixes gives simultaneous import insertions the ownership
// rule individual diagnostics cannot express: the same import is
// inserted once, and same-point insertions concatenate in the
// formatter's canonical path/go/name order. When the insertions open
// a new import group, only the last one carries the blank line that
// separates the group from the first declaration.
func orderImportFixes(applied []diag.Applied) []diag.Applied {
	groups := map[importGroupKey][]int{}
	for i, a := range applied {
		key, ok := importGroupOf(a)
		if !ok {
			continue
		}
		groups[key] = append(groups[key], i)
	}
	if len(groups) == 0 {
		return applied
	}

	emitted := map[importGroupKey]bool{}
	out := make([]diag.Applied, 0, len(applied))
	for _, a := range applied {
		key, ok := importGroupOf(a)
		if !ok {
			out = append(out, a)
			continue
		}
		if emitted[key] {
			continue
		}
		emitted[key] = true
		idxs := groups[key]
		sort.SliceStable(idxs, func(i, j int) bool {
			return importMetaLess(applied[idxs[i]].Import, applied[idxs[j]].Import)
		})
		seen := map[importIdentity]bool{}
		entries := make([]diag.Applied, 0, len(idxs))
		for _, idx := range idxs {
			cur := cloneApplied(applied[idx])
			id := importIdentityOf(cur.Import)
			if seen[id] {
				continue
			}
			seen[id] = true
			entries = append(entries, cur)
		}
		if len(entries) > 0 && entries[0].Import != nil && entries[0].Import.NewGroup {
			for i := 0; i+1 < len(entries); i++ {
				entries[i].Edits[0].Text = strings.TrimSuffix(entries[i].Edits[0].Text, "\n")
			}
		}
		out = append(out, entries...)
	}
	return out
}

func importGroupOf(a diag.Applied) (importGroupKey, bool) {
	if a.Import == nil || len(a.Edits) != 1 {
		return importGroupKey{}, false
	}
	sp := a.Edits[0].Span
	if sp.Start != sp.End {
		return importGroupKey{}, false
	}
	return importGroupKey{file: physicalInputKey(sp.File), start: sp.Start, end: sp.End}, true
}

func importIdentityOf(m *diag.ImportEdit) importIdentity {
	if m == nil {
		return importIdentity{}
	}
	return importIdentity{path: m.Path, go_: m.Go, name: m.Name}
}

func importMetaLess(a, b *diag.ImportEdit) bool {
	if a.Path != b.Path {
		return a.Path < b.Path
	}
	if a.Go != b.Go {
		return a.Go
	}
	return a.Name < b.Name
}

func cloneApplied(a diag.Applied) diag.Applied {
	a.Edits = append([]diag.Edit(nil), a.Edits...)
	return a
}

// fixApplicable reports whether every edit of f lands inside the
// allowed files without overlapping an already-accepted edit.
// Insertions at a span's edge do not overlap it.
func fixApplicable(f diag.Fix, files map[string]bool, taken map[string][]diag.Span) bool {
	for _, e := range f.Edits {
		if !e.Span.Valid() || (!files[e.Span.File] && !files[physicalInputKey(e.Span.File)]) {
			return false
		}
		for _, t := range taken[physicalInputKey(e.Span.File)] {
			if e.Span.Start < t.End && t.Start < e.Span.End {
				return false
			}
		}
	}
	return true
}

// emitFixStream renders the run's "applied" messages followed by the
// trailing summary in the requested format — the spec section 12
// stream for `gom fix`.
func emitFixStream(w io.Writer, format string, rep diag.Report, applied []diag.Applied, res diag.Resolver) error {
	if err := diag.WriteApplied(w, format, applied, res); err != nil {
		return err
	}
	if format == "text" {
		return rep.WriteText(w, res, diag.TextOptions{})
	}
	raw, err := rep.Summary().MarshalJSON()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", raw)
	return err
}

type repeatedStrings []string

func (r *repeatedStrings) String() string { return strings.Join(*r, ",") }
func (r *repeatedStrings) Set(v string) error {
	*r = append(*r, v)
	return nil
}

// runExplain implements `gom explain [-format F] [CODE ...]` (spec
// section 12): each code's error-code-table entry rendered as an
// "explanation" object (json) or a rustc-style block (text). With
// no code the JSON stream holds every registered code's entry and
// the text output is the compact index; a summary closes the JSON
// stream either way.
func runExplain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("explain", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of explain:

	gom explain [flags] [CODE ...]    explain diagnostic codes, e.g. "gom explain E0401"
	                        with no code, prints the index of every registered
	                        code (text) or all explanations (json)

Flags:`)
		fs.PrintDefaults()
	}
	format := reportFormatFlag(fs)
	var concepts repeatedStrings
	var searches repeatedStrings
	fs.Var(&concepts, "concept", "show a concept card by exact id or alias (repeatable)")
	fs.Var(&searches, "search", "search concept cards case-insensitively (repeatable)")
	listConcepts := fs.Bool("concepts", false, "list every concept card")
	if err := fs.Parse(args); err != nil {
		return flagError(err)
	}
	warnInvalidReportFormatEnv(fs, stderr, fs.Name())
	if err := checkFormat(*format); err != nil {
		fmt.Fprintf(stderr, "gom explain: %v\n", err)
		return diag.ExitInternal
	}

	conceptModes := 0
	if len(concepts) > 0 {
		conceptModes++
	}
	if len(searches) > 0 {
		conceptModes++
	}
	if *listConcepts {
		conceptModes++
	}
	if conceptModes > 0 && fs.NArg() > 0 {
		fmt.Fprintln(stderr, "gom explain: cannot combine concept flags with positional diagnostic codes")
		return diag.ExitInternal
	}
	if conceptModes > 1 {
		fmt.Fprintln(stderr, "gom explain: cannot combine --concept, --search, and --concepts")
		return diag.ExitInternal
	}
	if conceptModes == 1 {
		var cs []diag.Concept
		switch {
		case len(concepts) > 0:
			for _, name := range concepts {
				c, ok := diag.LookupConcept(name)
				if !ok {
					fmt.Fprintf(stderr, "gom explain: no concept %q is registered\n", name)
					return diag.ExitInternal
				}
				cs = append(cs, c)
			}
		case len(searches) > 0:
			seen := map[string]bool{}
			for _, q := range searches {
				for _, c := range diag.SearchConcepts(q) {
					if !seen[c.ID] {
						seen[c.ID] = true
						cs = append(cs, c)
					}
				}
			}
		case *listConcepts:
			cs = diag.ConceptTable()
		}
		if *format == "text" {
			var err error
			if *listConcepts {
				err = diag.WriteConceptIndex(stdout, cs)
			} else {
				err = diag.WriteConcepts(stdout, *format, cs)
			}
			if err != nil {
				fmt.Fprintf(stderr, "gom explain: %v\n", err)
				return diag.ExitInternal
			}
			if len(searches) > 0 && len(cs) == 0 {
				fmt.Fprintln(stderr, "gom explain: no matching concepts")
			}
			return diag.ExitSuccess
		}
		if err := diag.WriteConcepts(stdout, *format, cs); err != nil {
			fmt.Fprintf(stderr, "gom explain: %v\n", err)
			return diag.ExitInternal
		}
		if len(searches) > 0 {
			sum := (diag.Report{}).Summary()
			sum.ConceptSearch = &diag.ConceptSearchCounts{
				Queries: append([]string(nil), []string(searches)...),
				Results: len(cs),
			}
			return writeSummaryObjectLine(stdout, sum)
		}
		return writeSummaryLine(stdout)
	}

	if fs.NArg() == 0 {
		if *format == "text" {
			if err := diag.WriteCodeIndex(stdout, diag.CodeTable()); err != nil {
				fmt.Fprintf(stderr, "gom explain: %v\n", err)
				return diag.ExitInternal
			}
			return diag.ExitSuccess
		}
		var es []diag.Explanation
		for _, info := range diag.CodeTable() {
			es = append(es, diag.ExplanationOf(info))
		}
		if err := diag.WriteExplanations(stdout, *format, es); err != nil {
			fmt.Fprintf(stderr, "gom explain: %v\n", err)
			return diag.ExitInternal
		}
		return writeSummaryLine(stdout)
	}

	var es []diag.Explanation
	for _, a := range fs.Args() {
		c := diag.Code(strings.ToUpper(a))
		if !diag.WellFormed(c) {
			fmt.Fprintf(stderr, "gom explain: malformed code %q (want LCCNN, e.g. E0301)\n", a)
			return diag.ExitInternal
		}
		info, ok := diag.LookupCode(c)
		if !ok {
			fmt.Fprintf(stderr, "gom explain: no diagnostic code %s is registered\n", c)
			return diag.ExitInternal
		}
		es = append(es, diag.ExplanationOf(info))
	}
	if err := diag.WriteExplanations(stdout, *format, es); err != nil {
		fmt.Fprintf(stderr, "gom explain: %v\n", err)
		return diag.ExitInternal
	}
	if *format == "json" {
		return writeSummaryLine(stdout)
	}
	return diag.ExitSuccess
}

// writeSummaryLine emits the closing "summary" object of a stream
// that carries no diagnostics — for gom explain, which processes no
// source files.
func writeSummaryLine(w io.Writer) int {
	return writeSummaryObjectLine(w, (diag.Report{}).Summary())
}

func writeSummaryObjectLine(w io.Writer, sum diag.Summary) int {
	raw, err := sum.MarshalJSON()
	if err != nil {
		return diag.ExitInternal
	}
	if _, err := fmt.Fprintf(w, "%s\n", raw); err != nil {
		return diag.ExitInternal
	}
	return diag.ExitSuccess
}

// runSchema implements `gom schema` (spec section 12, item 7): the
// message format's JSON Schema on stdout. It is an artifact like
// `gom fmt`'s output, not a message-stream row, so no summary
// follows it.
func runSchema(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("schema", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, `Usage of schema:

	gom schema    print the JSON Schema of gom's compiler message format;
	              takes no positional arguments

Flags:`)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return flagError(err)
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "gom schema: takes no arguments\n")
		return diag.ExitInternal
	}
	if _, err := stdout.Write(diag.MessageSchema()); err != nil {
		fmt.Fprintf(stderr, "gom schema: %v\n", err)
		return diag.ExitInternal
	}
	return diag.ExitSuccess
}
