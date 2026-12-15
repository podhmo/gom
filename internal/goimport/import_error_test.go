package goimport

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/resolve"
)

func TestGoListImportErrorContextAndClassification(t *testing.T) {
	dir := t.TempDir()
	gomod := `module example.com/app

go 1.27

require (
	github.com/acme/mod v1.2.3
	github.com/acme/mod/sub v1.4.0
)
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("missing module readonly", func(t *testing.T) {
		err := goListImportError(dir, "github.com/new/pkg", "cannot find module providing package github.com/new/pkg: import lookup disabled by -mod=readonly")
		ie, ok := err.(*resolve.ImportResolutionError)
		if !ok {
			t.Fatalf("error type = %T", err)
		}
		if ie.Class != resolve.ImportFailureMissingModule || ie.FixCommand != "go get github.com/new/pkg" {
			t.Errorf("class/fix = %q/%q", ie.Class, ie.FixCommand)
		}
		if ie.ModuleRoot != dir || ie.ModulePath != "example.com/app" || ie.RequireState != "missing" || ie.GoSumState != "missing" {
			t.Errorf("module context = %+v", ie)
		}
	})

	t.Run("missing module with go get continuation", func(t *testing.T) {
		err := goListImportError(dir, "github.com/new/pkg", "no required module provides package github.com/new/pkg; to add it:\n\tgo get github.com/new/pkg")
		ie := err.(*resolve.ImportResolutionError)
		if ie.Class != resolve.ImportFailureMissingModule || ie.FixCommand != "go get github.com/new/pkg" {
			t.Errorf("class/fix = %q/%q", ie.Class, ie.FixCommand)
		}
	})

	t.Run("missing go sum", func(t *testing.T) {
		err := goListImportError(dir, "github.com/acme/mod/pkg", "missing go.sum entry for module providing package github.com/acme/mod/pkg; to add:\n\tgo mod download github.com/acme/mod")
		ie := err.(*resolve.ImportResolutionError)
		if ie.Class != resolve.ImportFailureMissingGoSum || ie.FixCommand != "go mod download github.com/acme/mod" {
			t.Errorf("class/fix = %q/%q", ie.Class, ie.FixCommand)
		}
		if ie.RequireState != "present" || ie.RequiredModule != "github.com/acme/mod" || ie.GoSumState != "missing" {
			t.Errorf("module context = %+v", ie)
		}
	})

	t.Run("go mod only checksum", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(dir, "go.sum"), []byte("github.com/acme/mod v1.2.3/go.mod h1:x=\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := goListImportError(dir, "github.com/acme/mod/pkg", "missing go.sum entry for module providing package github.com/acme/mod/pkg; to add:\n\tgo mod download github.com/acme/mod")
		ie := err.(*resolve.ImportResolutionError)
		if ie.GoSumState != "go_mod_only" {
			t.Errorf("go sum state = %q", ie.GoSumState)
		}
	})

	t.Run("no such std package", func(t *testing.T) {
		err := goListImportError(dir, "net/http/nope", "package net/http/nope is not in std (/go/src/net/http/nope)")
		ie := err.(*resolve.ImportResolutionError)
		if ie.Class != resolve.ImportFailureNoSuchPackage || ie.RequireState != "not_applicable" || ie.GoSumState != "not_applicable" {
			t.Errorf("classification = %+v", ie)
		}
	})

	t.Run("missing-module wording under existing requirement", func(t *testing.T) {
		err := goListImportError(dir, "github.com/acme/mod/absent", "no required module provides package github.com/acme/mod/absent; to add it:\n\tgo get github.com/acme/mod/absent")
		ie := err.(*resolve.ImportResolutionError)
		if ie.Class != resolve.ImportFailureNoSuchPackage || ie.FixCommand != "" {
			t.Errorf("class/fix = %q/%q", ie.Class, ie.FixCommand)
		}
	})

	t.Run("unknown stays unclassified", func(t *testing.T) {
		err := goListImportError(dir, "example.com/x", "network is unreachable")
		ie := err.(*resolve.ImportResolutionError)
		if ie.Class != "" || ie.FixCommand != "" || ie.UnderlyingError != "network is unreachable" {
			t.Errorf("unknown error was rewritten: %+v", ie)
		}
	})

	t.Run("compounded output stays unclassified", func(t *testing.T) {
		raw := "missing go.sum entry for module providing package github.com/acme/mod/pkg; to add:\n\tgo mod download github.com/acme/mod\nother package failed"
		err := goListImportError(dir, "github.com/acme/mod/pkg", raw)
		ie := err.(*resolve.ImportResolutionError)
		if ie.Class != "" || ie.FixCommand != "" {
			t.Errorf("compounded error was classified: %+v", ie)
		}
	})
}

func TestParseGoModRequirements(t *testing.T) {
	modulePath, reqs := parseGoModRequirements(`module example.com/app // comment

require github.com/single/dep v1.0.0

require (
	github.com/acme/mod v1.2.3 // indirect
	github.com/acme/mod/sub v1.4.0
)
`)
	if modulePath != "example.com/app" {
		t.Errorf("module path = %q", modulePath)
	}
	for path, want := range map[string]string{
		"github.com/single/dep":   "v1.0.0",
		"github.com/acme/mod":     "v1.2.3",
		"github.com/acme/mod/sub": "v1.4.0",
	} {
		if reqs[path] != want {
			t.Errorf("require %s = %q, want %q", path, reqs[path], want)
		}
	}
	mod, version := owningRequirement("github.com/acme/mod/sub/pkg", reqs)
	if mod != "github.com/acme/mod/sub" || version != "v1.4.0" {
		t.Errorf("longest owner = %q %q", mod, version)
	}
}

func TestGoListImportErrorNoModule(t *testing.T) {
	dir := t.TempDir()
	err := goListImportError(dir, "example.com/x", "no required module provides package example.com/x: go.mod file not found in current directory or any parent directory; see 'go help modules'")
	ie := err.(*resolve.ImportResolutionError)
	if ie.Class != resolve.ImportFailureNoGoModule || ie.RequireState != "no_module" || ie.GoSumState != "no_module" || ie.FixCommand != "" {
		t.Errorf("classification = %+v", ie)
	}
	if !strings.Contains(ie.Reason, "go list -export example.com/x:") {
		t.Errorf("reason lost go list context: %q", ie.Reason)
	}
}
