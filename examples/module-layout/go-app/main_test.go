package main

import (
	"testing"

	"example.com/gom-textkit"
)

func TestSlug(t *testing.T) {
	lower := textkit.MakeSlug(textkit.CaseStyle_Lower{}, "Hello, Go modules!")
	if got := textkit.SlugText(lower); got != "hello-go-modules" {
		t.Fatalf("lower slug = %q", got)
	}
	upper := textkit.MakeSlug(textkit.CaseStyle_Upper{}, "Hello, Go modules!")
	if got := textkit.SlugText(upper); got != "HELLO-GO-MODULES" {
		t.Fatalf("upper slug = %q", got)
	}
}
