package diag_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/diag"
)

func TestConceptTableShape(t *testing.T) {
	seen := map[string]bool{}
	categories := map[string]bool{
		"syntax": true, "types": true, "go-interop": true, "packages": true, "tooling": true, "concurrency": true,
	}
	for _, c := range diag.ConceptTable() {
		if seen[c.ID] {
			t.Errorf("duplicate concept id %q", c.ID)
		}
		seen[c.ID] = true
		if c.ID != strings.ToLower(c.ID) || strings.Contains(c.ID, " ") {
			t.Errorf("%q is not a kebab-case id", c.ID)
		}
		if !categories[c.Category] {
			t.Errorf("%s: unknown category %q", c.ID, c.Category)
		}
		if c.Title == "" || c.Summary == "" {
			t.Errorf("%s: missing title/summary", c.ID)
		}
		for _, code := range c.RelatedCodes {
			if _, ok := diag.LookupCode(code); !ok {
				t.Errorf("%s: unknown related code %s", c.ID, code)
			}
		}
	}
	if n := len(diag.ConceptTable()); n != 20 {
		t.Errorf("concept catalog size = %d, want the full curated catalog of 20 entries", n)
	}
}

func TestLookupAndSearchConcepts(t *testing.T) {
	if c, ok := diag.LookupConcept("type prefixed literal"); !ok || c.ID != "type-prefixed-record-literal" {
		t.Errorf("alias lookup = %v, %v", c.ID, ok)
	}
	for _, name := range []string{"nil", "null", "empty slice", "nil slice", "zero value"} {
		if c, ok := diag.LookupConcept(name); !ok || c.ID != "nil-and-empty-values" {
			t.Errorf("%q lookup = %v, %v", name, c.ID, ok)
		}
	}
	got := diag.SearchConcepts("CURRIED")
	if len(got) == 0 || got[0].ID != "curried-application" {
		t.Errorf("search results = %#v", got)
	}
	got = diag.SearchConcepts("non-nil empty")
	if len(got) == 0 || got[0].ID != "nil-and-empty-values" {
		t.Errorf("non-nil empty search results = %#v", got)
	}
	for _, query := range []string{"newline", "block item", "newline between match arms"} {
		got = diag.SearchConcepts(query)
		if len(got) == 0 || got[0].ID != "newline-and-block-separation" {
			t.Errorf("%q search results = %#v", query, got)
		}
	}
	got = diag.SearchConcepts("match arm")
	found := false
	for _, c := range got {
		found = found || c.ID == "newline-and-block-separation"
	}
	if !found {
		t.Errorf("match arm search results = %#v", got)
	}
	if c, ok := diag.LookupConcept("record spread"); ok {
		t.Errorf("record spread lookup = %v, true; replacement target should leave the catalog", c.ID)
	}
}

func TestWriteConcepts(t *testing.T) {
	c, ok := diag.LookupConcept("type-prefixed-record-literal")
	if !ok {
		t.Fatal("seed concept missing")
	}
	var jbuf bytes.Buffer
	if err := diag.WriteConcepts(&jbuf, "json", []diag.Concept{c}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"kind":"concept"`, `"id":"type-prefixed-record-literal"`, `"related_codes":["E0407"]`} {
		if !strings.Contains(jbuf.String(), want) {
			t.Errorf("json concept missing %s: %s", want, jbuf.String())
		}
	}
	var tbuf bytes.Buffer
	if err := diag.WriteConcepts(&tbuf, "text", []diag.Concept{c}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tbuf.String(), "concept[type-prefixed-record-literal]: type-prefixed record literal") {
		t.Errorf("text concept = %q", tbuf.String())
	}
}
