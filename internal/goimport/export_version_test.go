package goimport

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/podhmo/gom/internal/resolve"
	"github.com/podhmo/gom/internal/syntax"
)

func TestLoadExportDataVersionMismatchDiagnostic(t *testing.T) {
	export, _, _, _, err := goExport("go", "", "strconv")
	if err != nil {
		t.Fatalf("goExport(strconv): %v", err)
	}
	data, err := os.ReadFile(export)
	if err != nil {
		t.Fatal(err)
	}
	marker := []byte("$$B\nu")
	off := bytes.Index(data, marker)
	if off < 0 {
		t.Fatal("unified export data marker not found")
	}
	versionOff := off + len(marker)
	binary.LittleEndian.PutUint32(data[versionOff:versionOff+4], 1<<30)

	dir := t.TempDir()
	futureExport := filepath.Join(dir, "future-export")
	if err := os.WriteFile(futureExport, data, 0o644); err != nil {
		t.Fatal(err)
	}
	mod := filepath.Join(dir, "mod")
	srcDir := filepath.Join(mod, "future")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mod, "go.mod"), []byte("module example.com\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gobin := filepath.Join(dir, "go")
	script := `#!/bin/sh
if [ "$1" = env ]; then
  if [ "$2" = GOVERSION ]; then
    echo go1.99.0
    exit 0
  fi
  exec go "$@"
fi
if [ "$1" = list ]; then
  printf 'example.com/future|` + futureExport + `|` + srcDir + `|6675747572652e676f |\n'
  exit 0
fi
exec go "$@"
`
	if err := os.WriteFile(gobin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	l := New(&Config{Dir: mod, GoBin: gobin})
	_, err = l.Load("example.com/future", true)
	if err == nil {
		t.Fatal("Load succeeded despite future export data")
	}
	ie, ok := errors.AsType[*resolve.ImportResolutionError](err)
	if !ok {
		t.Fatalf("error type = %T, want ImportResolutionError: %v", err, err)
	}
	if ie.Class != resolve.ImportFailureExportDataVersionMismatch {
		t.Errorf("class = %q, want %q", ie.Class, resolve.ImportFailureExportDataVersionMismatch)
	}
	if !strings.Contains(ie.UnderlyingError, "export data version") {
		t.Errorf("underlying error = %q", ie.UnderlyingError)
	}
	wantAction := fmt.Sprintf("use a gom binary built with Go 1.99.0 or newer, or rerun with `GOTOOLCHAIN=%s` when the module permits that toolchain", runtime.Version())
	if ie.NextAction != wantAction {
		t.Errorf("next action = %q, want %q", ie.NextAction, wantAction)
	}

	sf, ds := syntax.Parse([]byte("package main\n\nimport go \"example.com/future\"\n"), "main.gom")
	if len(ds) != 0 {
		t.Fatalf("parse diags = %v", ds)
	}
	_, ds = resolve.File(sf, &resolve.Config{Loader: l})
	if len(ds) != 1 || string(ds[0].Code) != "E0203" {
		t.Fatalf("resolve diags = %v, want one E0203", ds)
	}
	d := ds[0]
	if d.Data["class"] != resolve.ImportFailureExportDataVersionMismatch {
		t.Errorf("diagnostic class = %v", d.Data["class"])
	}
	if d.Data["next_action"] != wantAction {
		t.Errorf("diagnostic next_action = %v, want %q", d.Data["next_action"], wantAction)
	}
	if d.Data["dependent_inference"] != "unavailable" {
		t.Errorf("dependent_inference = %v, want unavailable", d.Data["dependent_inference"])
	}
	const note = "type inference depending on this import is unavailable; fix this import before reading downstream type errors"
	if len(d.Notes) != 1 || d.Notes[0] != note {
		t.Errorf("notes = %v, want [%q]", d.Notes, note)
	}
	wantMessage := `cannot resolve import "example.com/future" (export data version mismatch); ` + wantAction
	if d.Message != wantMessage {
		t.Errorf("diagnostic message = %q, want %q", d.Message, wantMessage)
	}
}

type panicImporter struct {
	value any
}

func (p panicImporter) Import(path string) (*types.Package, error) {
	panic(p.value)
}

func TestImportGoPackageConvertsDependencyVersionMismatch(t *testing.T) {
	value := fmt.Errorf("cannot decode %q, export data version 5 is greater than maximum supported version 4", "example.com/other")
	_, err := importGoPackage(panicImporter{value: value}, "example.com/future", "go", "")
	if err == nil {
		t.Fatal("dependency version mismatch did not convert to an error")
	}
	ie, ok := errors.AsType[*resolve.ImportResolutionError](err)
	if !ok || ie.Class != resolve.ImportFailureExportDataVersionMismatch {
		t.Fatalf("error = %T %+v, want export data version ImportResolutionError", err, err)
	}
}

func TestImportGoPackageOnlyRecoversVersionMismatch(t *testing.T) {
	malformedVersion := fmt.Errorf("cannot decode %q, export data version five is greater than maximum supported version 4", "example.com/other")
	for name, value := range map[string]any{
		"internal error":    errors.New("boom"),
		"malformed version": malformedVersion,
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				got := recover()
				if got != value {
					t.Fatalf("panic = %#v, want original %#v", got, value)
				}
			}()
			_, _ = importGoPackage(panicImporter{value: value}, "example.com/future", "go", "")
		})
	}
}
