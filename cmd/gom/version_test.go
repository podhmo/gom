package main

import (
	"runtime/debug"
	"testing"
)

func TestBuildInfoVersion(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		bi   *debug.BuildInfo
		ok   bool
		want string
	}{
		{"no build info", nil, false, "(unknown)"},
		{"empty version", &debug.BuildInfo{}, true, "(unknown)"},
		{"source build", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, true, "(devel)"},
		{"vcs-stamped source build", &debug.BuildInfo{Main: debug.Module{Version: "v0.1.1-0.20261215173933-652ca1827241+dirty"}}, true, "v0.1.1-0.20261215173933-652ca1827241+dirty"},
		{"release build", &debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}}, true, "v0.1.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := buildInfoVersion(tc.bi, tc.ok); got != tc.want {
				t.Errorf("buildInfoVersion = %q, want %q", got, tc.want)
			}
		})
	}
}
