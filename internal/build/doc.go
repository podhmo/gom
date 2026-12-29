// Package build ties the compiler pipeline together for one package
// compile unit: CompileFiles runs the six phases (parse → resolve →
// check → pattern → lower → codegen) over the .gom files of one
// package as a unit — a top-level name one file declares is visible
// in the others — and Compile is the single-file degenerate case.
//
// Cross-package orchestration intentionally lives in the cmd/gom
// driver rather than this package: module-local dependency expansion,
// the topological/parallel compile schedule, the persistent build
// cache, and .gomi regeneration observe compiler inputs and outputs
// at the driver boundary (docs/decisions/2026-11-18-incremental-build-cache.md).
// This package therefore has no package graph or persistent cache of
// its own; absence here is a placement decision, not missing work.
package build
