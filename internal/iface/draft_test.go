package iface

import "testing"

func TestPriorQualifierImportsPresentDistinguishesImportedGoAlias(t *testing.T) {
	key := importKey{path: "example.com/casego", goImport: true}
	d := &drafter{
		priorAliases: map[string]importKey{"Go": key},
		imports:      map[importKey]imp{},
	}
	if d.priorQualifierImportsPresent("let x : Box Go.Duration") {
		t.Fatal("imported Go alias was treated as the builtin Go pseudo-package")
	}
	d.imports[key] = imp{key: key, alias: "Go"}
	if !d.priorQualifierImportsPresent("let x : Box Go.Duration") {
		t.Fatal("present imported Go alias was rejected")
	}
	delete(d.priorAliases, "Go")
	delete(d.imports, key)
	if !d.priorQualifierImportsPresent("fn use (x: Box Go.Any) -> Unit") {
		t.Fatal("builtin Go pseudo-package was treated as an import")
	}
}
