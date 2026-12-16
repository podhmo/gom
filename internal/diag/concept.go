package diag

import (
	"fmt"
	"io"
	"strings"
)

// Concept is one small language/tooling card in the gom explain
// catalog. It points to the canonical long-form documentation rather
// than copying it.
type Concept struct {
	ID           string
	Title        string
	Category     string
	Summary      string
	Spec         []string
	Guide        []string
	RelatedCodes []Code
	Keywords     []string
	Aliases      []string
	Example      string
}

// conceptTable is the seed catalog. Order is the stable output order
// of index and search results.
var conceptTable = []Concept{
	{
		ID:       "type-prefixed-record-literal",
		Title:    "type-prefixed record literal",
		Category: "syntax",
		Summary:  "Prefix a record literal with its type when field names alone do not identify the record type.",
		Spec:     []string{"3"},
		Guide:    []string{"references/language-fundamentals.md"},
		RelatedCodes: []Code{
			"E0407",
		},
		Keywords: []string{"record literal", "ambiguous record", "type annotation"},
		Aliases:  []string{"type prefixed literal", "typed record literal"},
		Example:  "TypeName { field = value }",
	},
	{
		ID:       "curried-application",
		Title:    "curried application",
		Category: "syntax",
		Summary:  "Gom functions are curried: supplying fewer positional arguments produces a function value.",
		Spec:     []string{"2"},
		Guide:    []string{"references/language-fundamentals.md"},
		Keywords: []string{"partial application", "function call", "missing argument"},
		Example:  "let add1 = add 1",
	},
	{
		ID:           "labeled-arguments",
		Title:        "labeled arguments",
		Category:     "syntax",
		Summary:      "Parameters declared with ~name are supplied as ~name: value and may be partially applied in Gom calls.",
		Spec:         []string{"2"},
		Guide:        []string{"references/language-fundamentals.md"},
		RelatedCodes: []Code{"E0404", "E0405", "E0406", "E0408"},
		Keywords:     []string{"named argument", "required label", "optional label"},
		Example:      "transfer alice ~to: bob ~amount: 100",
	},
	{
		ID:           "match-patterns",
		Title:        "match patterns",
		Category:     "syntax",
		Summary:      "Match arms use constructor, literal, variable, wildcard, as, and or patterns; coverage is checked exhaustively.",
		Spec:         []string{"4"},
		Guide:        []string{"references/language-fundamentals.md"},
		RelatedCodes: []Code{"E0301", "E0302", "E0303", "E0304"},
		Keywords:     []string{"pattern matching", "or pattern", "as pattern", "exhaustiveness"},
		Example:      "match x { Some v -> v, None -> 0 }",
	},
	{
		ID:           "pipe-operators",
		Title:        "pipe operators",
		Category:     "syntax",
		Summary:      "|> pipes a value into the next call; |?> chains Result-returning steps while wrapping errors.",
		Spec:         []string{"1"},
		Guide:        []string{"references/language-fundamentals.md"},
		RelatedCodes: []Code{"E0401", "E0410", "E0411"},
		Keywords:     []string{"pipeline", "result pipe", "|?>", "|>"},
		Example:      "input |> parse |> validate",
	},
	{
		ID:       "option-type",
		Title:    "Option type",
		Category: "types",
		Summary:  "Option a represents a value that may be absent as Some v or None; absentness stays explicit in the type.",
		Spec:     []string{"3"},
		Guide:    []string{"references/language-fundamentals.md"},
		Keywords: []string{"optional value", "nullable", "Some", "None"},
		Example:  "match x { Some v -> v, None -> fallback }",
	},
	{
		ID:           "result-type",
		Title:        "Result type",
		Category:     "types",
		Summary:      "Result a e represents success as Ok v or failure as Err e; try and |?> propagate errors explicitly.",
		Spec:         []string{"3"},
		Guide:        []string{"references/language-fundamentals.md", "references/diagnostics.md"},
		RelatedCodes: []Code{"E0402", "E0410", "E0411"},
		Keywords:     []string{"error handling", "try", "Ok", "Err"},
		Example:      "let v = try parse input",
	},
	{
		ID:           "type-test-match",
		Title:        "type-test match",
		Category:     "types",
		Summary:      "A match on a Go interface can use Go type assertions in name : Type arms with a final catch-all.",
		Spec:         []string{"4"},
		Guide:        []string{"references/go-interop.md"},
		RelatedCodes: []Code{"E0306", "E0307", "E0308", "E0309"},
		Keywords:     []string{"type assertion", "type switch", "interface"},
		Example:      "match x { s : String -> s, _ -> \"\" }",
	},
	{
		ID:       "import-go",
		Title:    "import go",
		Category: "go-interop",
		Summary:  "import go reads exported Go package members into Gom-facing types without currying Go calls.",
		Spec:     []string{"8"},
		Guide:    []string{"references/go-interop.md"},
		Keywords: []string{"Go package", "foreign function", "interop"},
		Example:  "import go \"strings\"",
	},
	{
		ID:           "go-conv",
		Title:        "Go.conv conversion",
		Category:     "go-interop",
		Summary:      "Go.conv performs explicit conversions admitted by Go conversion rules, including named scalar types.",
		Spec:         []string{"8"},
		Guide:        []string{"references/go-interop.md"},
		RelatedCodes: []Code{"E0507"},
		Keywords:     []string{"numeric conversion", "named Go type", "cast"},
		Example:      "let n = Go.conv x : Int64",
	},
	{
		ID:           "extern-signature-override",
		Title:        "extern signature override",
		Category:     "go-interop",
		Summary:      "extern go declarations override how an exported Go function signature is viewed from Gom.",
		Spec:         []string{"8"},
		Guide:        []string{"references/go-interop.md"},
		RelatedCodes: []Code{"E0509"},
		Keywords:     []string{"extern go", "signature override", "Go error mapping"},
		Example:      "extern go \"io\" { fn Copy (~dst: Writer) (~src: Reader) -> Result Int64 GoError }",
	},
	{
		ID:           "go-any-extraction",
		Title:        "Go.Any extraction",
		Category:     "go-interop",
		Summary:      "Go.try_as extracts a typed value from Go.Any as an Option instead of panicking on mismatch.",
		Spec:         []string{"8"},
		Guide:        []string{"references/go-interop.md"},
		RelatedCodes: []Code{"E0514"},
		Keywords:     []string{"any extraction", "comma ok", "type assertion"},
		Example:      "Go.try_as x : Option Int",
	},
	{
		ID:           "package-interface",
		Title:        "package interface (.gomi)",
		Category:     "packages",
		Summary:      "A .gomi file declares the public interface of a Gom package and is normally generated with gom info.",
		Spec:         []string{"9"},
		Guide:        []string{"references/interface-files.md", "references/project-layout.md"},
		RelatedCodes: []Code{"E0601", "E0602", "E0603", "E0604"},
		Keywords:     []string{"gomi", "public interface", "package export"},
		Example:      "gom info -o fraction/fraction.gomi fraction",
	},
	{
		ID:           "newline-and-block-separation",
		Title:        "newline and block separation",
		Category:     "syntax",
		Summary:      "Newlines separate block items and match arms by token rules, not indentation; continue a line after operators, commas, arrows, or open delimiters.",
		Spec:         []string{"1"},
		Guide:        []string{"SKILL.md", "references/language-fundamentals.md"},
		RelatedCodes: []Code{"E0101"},
		Keywords:     []string{"newline", "block item", "line break", "indentation", "semicolon"},
		Aliases:      []string{"newline between match arms", "match arm separation", "block separation", "newline rules"},
		Example:      "{\n  ignore x\n  y\n}",
	},
	{
		ID:           "structural-equality",
		Title:        "structural equality",
		Category:     "types",
		Summary:      "== and != compare function-free values structurally; abstract or function-containing types need an explicit comparator.",
		Spec:         []string{"3"},
		Guide:        []string{"references/language-fundamentals.md", "references/ad-hoc-polymorphism.md"},
		RelatedCodes: []Code{"E0409"},
		Keywords:     []string{"equality", "comparator", "assert_eq", "Eq"},
		Example:      "assert_eq got want",
	},
	{
		ID:           "go-slice-ownership",
		Title:        "Go.Slice ownership",
		Category:     "go-interop",
		Summary:      "Go.Slice is Go-owned mutable backing shared without copying; List crossing a Go boundary is copied unless forwarding stays Go.Slice-to-Go.Slice.",
		Spec:         []string{"8"},
		Guide:        []string{"references/go-interop.md"},
		RelatedCodes: []Code{"W0501"},
		Keywords:     []string{"slice copy", "mutable slice", "copied List", "in-place mutation"},
		Example:      "extern go \"slices\" { fn Sort (xs: Go.Slice Int) -> Unit }",
	},
	{
		ID:           "nil-and-empty-values",
		Title:        "nil and empty values",
		Category:     "go-interop",
		Summary:      "Use Go.nil only when nil itself is meaningful; use Ptr.is_nil/to_option for pointer reads, and Go.Slice.empty/Go.Map.make for non-nil empty collections.",
		Spec:         []string{"8"},
		Guide:        []string{"references/go-interop.md"},
		RelatedCodes: []Code{"E0407", "E0513"},
		Keywords:     []string{"Go.nil", "Ptr.nil", "empty collection", "non-nil empty slice", "JSON null", "Option"},
		Aliases:      []string{"nil", "null", "empty slice", "nil slice", "zero value"},
		Example:      "let xs : Go.Slice String = Go.Slice.empty ()",
	},
	{
		ID:           "concurrency-primitives",
		Title:        "concurrency primitives",
		Category:     "concurrency",
		Summary:      "go blocks spawn concurrent Unit work; Chan and select model communication, while Task joins background results explicitly.",
		Spec:         []string{"10"},
		Guide:        []string{"references/concurrency.md"},
		RelatedCodes: []Code{"E0701", "E0703", "E0704", "E0705", "W0701", "W0702"},
		Keywords:     []string{"go block", "channel", "select", "Task", "spawn"},
		Example:      "go { Chan.send ch value }",
	},
	{
		ID:           "tests-and-assertions",
		Title:        "tests and assertions",
		Category:     "tooling",
		Summary:      "test blocks and @test helpers can use assert/assert_eq; snapshot stays test-block-only and assertions stay out of runtime code.",
		Spec:         []string{"11"},
		Guide:        []string{"references/language-fundamentals.md"},
		RelatedCodes: []Code{"E0801", "E0802", "E0803", "E0804", "E9005"},
		Keywords:     []string{"test block", "assert", "assert_eq", "gom test"},
		Example:      "@test fn addition_works () -> Unit = { assert_eq (add 1 2) 3 }",
	},
	{
		ID:       "exact-position-inspection",
		Title:    "exact-position inspection",
		Category: "tooling",
		Summary:  "gom inspect hover shows the type/doc at FILE:LINE:COL; peek-def jumps to its definition. compile_ok=false means a best-effort answer from a failed compile.",
		Spec:     []string{"12"},
		Guide:    []string{"references/diagnostics.md"},
		Keywords: []string{"gom inspect", "hover", "definition jump", "type at cursor"},
		Example:  "gom inspect hover --loc main.gom:10:5 --json main.gom",
	},
}

// ConceptTable returns the catalog in its stable output order.
func ConceptTable() []Concept {
	out := make([]Concept, len(conceptTable))
	copy(out, conceptTable)
	return out
}

// LookupConcept finds a concept by exact id or alias, case-insensitively.
func LookupConcept(name string) (Concept, bool) {
	want := strings.ToLower(strings.TrimSpace(name))
	for _, c := range conceptTable {
		if strings.ToLower(c.ID) == want || strings.ToLower(c.Title) == want {
			return c, true
		}
		for _, a := range c.Aliases {
			if strings.ToLower(a) == want {
				return c, true
			}
		}
	}
	return Concept{}, false
}

// SearchConcepts returns concepts whose id, title, aliases, summary,
// or keywords contain query, case-insensitively, in catalog order.
func SearchConcepts(query string) []Concept {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	var out []Concept
	for _, c := range conceptTable {
		fields := []string{c.ID, c.Title, c.Summary}
		fields = append(fields, c.Aliases...)
		fields = append(fields, c.Keywords...)
		for _, f := range fields {
			if strings.Contains(strings.ToLower(f), q) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// wireConcept is the JSON shape of a "concept" object (spec section 12).
type wireConcept struct {
	Kind         string   `json:"kind"`
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Category     string   `json:"category"`
	Summary      string   `json:"summary"`
	Spec         []string `json:"spec,omitempty"`
	Guide        []string `json:"guide,omitempty"`
	RelatedCodes []string `json:"related_codes,omitempty"`
	Keywords     []string `json:"keywords,omitempty"`
	Aliases      []string `json:"aliases,omitempty"`
	Example      string   `json:"example,omitempty"`
}

// MarshalConcept renders c as one spec section 12 "concept" object.
func MarshalConcept(c Concept) ([]byte, error) {
	codes := make([]string, len(c.RelatedCodes))
	for i, code := range c.RelatedCodes {
		codes[i] = string(code)
	}
	return marshalJSON(wireConcept{
		Kind:         string(KindConcept),
		ID:           c.ID,
		Title:        c.Title,
		Category:     c.Category,
		Summary:      c.Summary,
		Spec:         c.Spec,
		Guide:        c.Guide,
		RelatedCodes: codes,
		Keywords:     c.Keywords,
		Aliases:      c.Aliases,
		Example:      c.Example,
	})
}

// WriteConcepts writes concept cards as JSON lines or readable text.
func WriteConcepts(w io.Writer, format string, cs []Concept) error {
	for i, c := range cs {
		if format == "text" {
			if i > 0 {
				if _, err := fmt.Fprintln(w); err != nil {
					return err
				}
			}
			if err := writeConceptText(w, c); err != nil {
				return err
			}
			continue
		}
		raw, err := MarshalConcept(c)
		if err != nil {
			return err
		}
		if err := writeLine(w, raw); err != nil {
			return err
		}
	}
	return nil
}

func writeConceptText(w io.Writer, c Concept) error {
	if _, err := fmt.Fprintf(w, "concept[%s]: %s\n", c.ID, c.Title); err != nil {
		return err
	}
	attrs := "category: " + c.Category
	if len(c.Spec) > 0 {
		attrs += " · spec: §" + strings.Join(c.Spec, ", §")
	}
	if _, err := fmt.Fprintf(w, "%s\n\n%s\n", attrs, c.Summary); err != nil {
		return err
	}
	if len(c.Guide) > 0 {
		if _, err := fmt.Fprintf(w, "\nGuide:\n\n%s\n", strings.Join(c.Guide, "\n")); err != nil {
			return err
		}
	}
	if len(c.RelatedCodes) > 0 {
		codes := make([]string, len(c.RelatedCodes))
		for i, code := range c.RelatedCodes {
			codes[i] = string(code)
		}
		if _, err := fmt.Fprintf(w, "\nRelated codes: %s\n", strings.Join(codes, ", ")); err != nil {
			return err
		}
	}
	if c.Example != "" {
		if _, err := fmt.Fprintf(w, "\nExample:\n\n%s\n", c.Example); err != nil {
			return err
		}
	}
	return nil
}

// WriteConceptIndex writes one compact line per concept.
func WriteConceptIndex(w io.Writer, cs []Concept) error {
	for _, c := range cs {
		if _, err := fmt.Fprintf(w, "%s  %s\n", c.ID, c.Title); err != nil {
			return err
		}
	}
	return nil
}
