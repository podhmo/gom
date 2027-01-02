package diag

//go:generate go test -run TestErrorCodesDocInSync -update

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Phase identifies the compiler component responsible for emitting a
// diagnostic code. It names the internal package (or the driver / lint
// passes) so that the table can point readers at the implementation that
// produces the diagnostic. It is not part of the wire format.
type Phase string

const (
	// PhaseDriver covers diagnostics emitted by cmd/gom and
	// internal/build, including Go toolchain diagnostics mapped back to
	// .gom positions ("source": "go", spec section 12 item 6).
	PhaseDriver Phase = "driver"
	// PhaseSyntax covers lexing and parsing (internal/syntax).
	PhaseSyntax Phase = "syntax"
	// PhaseResolve covers name resolution (internal/resolve).
	PhaseResolve Phase = "resolve"
	// PhaseCheck covers type checking (internal/check).
	PhaseCheck Phase = "check"
	// PhasePattern covers exhaustiveness and redundancy
	// (internal/pattern).
	PhasePattern Phase = "pattern"
	// PhaseLower covers desugaring to Core IR (internal/lower).
	PhaseLower Phase = "lower"
	// PhaseCodegen covers Go code generation (internal/codegen).
	PhaseCodegen Phase = "codegen"
	// PhaseIface covers .gomi interface files and the
	// implementation/interface comparison (internal/iface).
	PhaseIface Phase = "iface"
	// PhaseGoImport covers the Go-package import machinery
	// (internal/goimport).
	PhaseGoImport Phase = "goimport"
	// PhaseLint covers lints such as the mutable-sharing warnings of
	// spec section 10 (P5-2): advisory diagnostics emitted by the
	// post-inference sweep inside check (lintMutableSharing).
	PhaseLint Phase = "lint"
	// PhaseEval covers the typed-AST evaluator (internal/eval), the
	// tree-walking interpreter behind the semantics-comparison
	// testing of docs/design.md section 7.
	PhaseEval Phase = "eval"
)

// phases is the closed set of valid Phase values, in display order.
var phases = []Phase{
	PhaseDriver,
	PhaseSyntax,
	PhaseResolve,
	PhaseCheck,
	PhasePattern,
	PhaseLower,
	PhaseCodegen,
	PhaseIface,
	PhaseGoImport,
	PhaseLint,
	PhaseEval,
}

// validPhase reports whether p is one of the declared phases.
func validPhase(p Phase) bool {
	return slices.Contains(phases, p)
}

// Category groups the codes that share a two-digit range. The middle
// two digits of a code name the category; the letter gives the severity
// and the last two digits are a serial inside the category
// (LCCNN — see docs/decisions/2026-11-02-error-code-table.md).
type Category struct {
	// Number is the two-digit category prefix, e.g. "03".
	Number string
	// Title is a short English name, e.g. "Pattern matching".
	Title string
	// Blurb is a one-sentence description of the category's scope.
	Blurb string
}

// categories is the closed set of valid categories, in numeric order.
// New categories are appended (up to "99") as the language grows; a
// category number never changes meaning.
var categories = []Category{
	{"00", "Compiler and toolchain",
		"Driver-level diagnostics: failures of the compiler itself and Go toolchain messages mapped back to .gom sources."},
	{"01", "Syntax",
		"Lexing and parsing errors of .gom and .gomi sources (internal/syntax)."},
	{"02", "Name resolution",
		"Undefined or duplicate names, imports, and attributes (internal/resolve)."},
	{"03", "Pattern matching",
		"Exhaustiveness, redundancy, and pattern-shape rules of match, let, and function parameters (internal/pattern)."},
	{"04", "Type checking",
		"Unification failures and the expression-level typing rules of the spec (internal/check)."},
	{"05", "Go interop",
		"Go calls, the `_` placeholder, spreads, conversions, and symbols that Gom cannot represent (internal/check and internal/goimport)."},
	{"06", "Packages and interfaces",
		"Package layout, .gomi presence and contents, and implementation-to-interface agreement (internal/iface, internal/build)."},
	{"07", "Concurrency",
		"The go/select/channel rules of spec section 10 and the mutable-sharing lints."},
	{"08", "Tests",
		"Test declarations, the @test scope, and assertions (spec section 11)."},
	{"09", "Lowering",
		"User-facing diagnostics of the desugaring phase (internal/lower) — the @tailrec requirement rules of spec section 1 and limits of the desugaring step such as equality comparator expansion."},
	{"90", "Evaluation",
		"Run-time diagnostics of the typed-AST evaluator (internal/eval): unsupported constructs, panics, and broken interpreter invariants."},
}

// categoryNumbers returns the valid category prefixes for validation.
func categoryNumbers() map[string]bool {
	m := make(map[string]bool, len(categories))
	for _, c := range categories {
		m[c.Number] = true
	}
	return m
}

// Categories returns the defined code categories in numeric order.
func Categories() []Category {
	return slices.Clone(categories)
}

// CodeInfo is one entry of the error-code table: the metadata attached
// to a stable diagnostic code. The table is the single source of truth
// read by `gom explain` (spec section 12, kind "explanation"), rendered
// into docs/error-codes.md, and consulted by `gom schema`.
type CodeInfo struct {
	// Code is the stable identifier, e.g. "E0301".
	Code Code
	// Severity is the severity diagnostics with this code are emitted
	// with. It must agree with the code's leading letter
	// (E = error, W = warning, N = note).
	Severity Severity
	// Title is a one-line English description of the diagnostic.
	Title string
	// Explanation is the longer prose shown by `gom explain <code>`:
	// what the rule is, why the compiler reports it, and how to fix
	// the code. Markdown formatting is allowed.
	Explanation string
	// Phase is the compiler component that emits the diagnostic.
	Phase Phase
	// Spec optionally names the spec.md section that defines the rule,
	// e.g. "4" or "8.2".
	Spec string
	// Example is an optional .gom fragment that illustrates the
	// diagnostic trigger, shown by `gom explain`. Fragments are
	// explanatory, not self-contained programs: they may omit
	// declarations/imports and may be intentionally invalid. Diagnostic
	// behavior is validated by spec fixtures or the explicit coverage
	// classification, not by compiling these fragments.
	Example string
	// Retired marks a code that is no longer emitted. Retired codes
	// stay in the table forever so their numbers are never reused
	// (spec section 12 item 2).
	Retired bool
	// Relaxable marks a code that a `//gom:allow` directive may demote
	// from error to warning (spec section 12): only diagnostics the
	// pipeline can recover from locally qualify — an E0301 match still
	// compiles (the uncovered case panics), an E0302 arm can be
	// dropped. Codes whose downstream phases need sound input are
	// never relaxable.
	Relaxable bool
}

// codeRE is the code format: a severity letter, a two-digit category,
// and a two-digit serial (LCCNN).
var codeRE = regexp.MustCompile(`^[EWN][0-9]{4}$`)

// specRE validates the optional Spec field ("4", "8.2", ...).
var specRE = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

// WellFormed reports whether c has the LCCNN code shape. Well-formedness
// says nothing about registration: use LookupCode for that.
func WellFormed(c Code) bool {
	return codeRE.MatchString(string(c))
}

// expectedSeverity maps the code's leading letter to its severity.
func expectedSeverity(c Code) Severity {
	switch string(c)[0] {
	case 'E':
		return SeverityError
	case 'W':
		return SeverityWarning
	case 'N':
		return SeverityNote
	default:
		return 0
	}
}

// codeTable is the registry of every diagnostic code, sorted by code.
// When adding a code, take the lowest free serial in the right
// category; never reuse a number, even after its diagnostic is
// removed — mark the entry Retired instead.
var codeTable = []CodeInfo{
	{
		Code:     "E0001",
		Severity: SeverityError,
		Title:    "Go toolchain reported an error",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `A command from the Go toolchain (go build, go vet, go test) failed
on code generated from a .gom source. The diagnostic is mapped back to
the .gom position and marked with "source": "go" so it can be told apart
from diagnostics produced by gom itself (spec section 12 item 6). The
original tool output is carried in the diagnostic's structured data.

Some E0001s describe the surrounding Go module rather than generated
code. When Go reports a missing go.sum entry, the diagnostic message
lifts the exact remediation ("go get ...") out of the tool's continuation
line; structured data carries "missing_package", "imported_by" when Go
reports it, and "add_command". Run the shown command in the consuming
module and retry.

Other E0001s usually indicate a compiler bug rather than a mistake in the
.gom source: generated code is expected to always pass Go's own checks.

When go vet reports exactly "non-constant format string in call to
fmt.Fprintf", "non-constant format string in call to fmt.Printf", or
"non-constant format string in call to fmt.Sprintf", the diagnostic
carries a narrower note naming the matching non-format counterpart
(fmt.Fprint, fmt.Print, or fmt.Sprint): use it for an already-assembled
string, or keep the format string constant and pass values as arguments.
Custom printf wrappers do not carry this note because their writer and
result contracts are not fixed. Gom string interpolation already
assembles text, so passing it as a printf format is usually not
intended.`,
	},

	{
		Code:     "E0002",
		Severity: SeverityError,
		Title:    "invalid input path",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `The path of a .gom input contains a control character or invalid
UTF-8 and was refused before compilation. The path is written verbatim
into "//line" operands in generated Go (docs/design.md section 2.2),
into diagnostic spans, and into JSON output — a newline or carriage
return in it would split an emitted line and inject a spurious
directive, and undecodable bytes would leak into the generated file.
Rename the file; the check covers every Unicode control character (Cc)
and rejects strings that are not valid UTF-8 at all.`,
	},

	{
		Code:     "E0003",
		Severity: SeverityError,
		Title:    "output could not be written",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `A generated output file could not be written. The most common
cause is the clobber guard: the target file exists without the
generated-code marker (// Code generated by gom. DO NOT EDIT.), so it
is treated as handwritten and never overwritten — move handwritten Go
to shim.go (or shim_test.go for test files) or remove the file. Other
causes are filesystem errors such as permissions or a full disk. Write failures
are diagnostics rather than internal errors (exit 2): they are
environment problems the user can fix, and reporting them in the
stream keeps the summary's ok flag honest. The
diagnostic is positionless because the failure belongs to the output
path, not to a .gom source position.`,
	},

	{
		Code:     "E0004",
		Severity: SeverityError,
		Title:    "platform-constrained file name",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `A .gom file whose base name ends in a Go build-constraint suffix
("_GOOS", "_GOARCH", or "_GOOS_GOARCH" — for example value_linux.gom)
is refused before compilation. The generated Go file would carry the
constraint, but gom compiles every sibling .gom into one package unit
unconditionally, so the same name would either collide across
platform-specific siblings or silently drop out of the package on
other platforms. Platform-specific implementations belong in Go:
declare the signature once with @extern in .gom and write the bodies
in hand-written constraint-suffixed .go files of the same package —
the Go toolchain checks platform coverage at build time (spec section
12, docs/decisions/2026-12-03-platform-constrained-gom-files.md).`,
		Example: `// value_linux.gom — refused: write the platform-specific body
// in a hand-written value_linux.go backing an @extern declaration`,
	},

	{
		Code:     "E0005",
		Severity: SeverityError,
		Title:    "reserved test output file name",
		Phase:    PhaseDriver,
		Spec:     "5",
		Explanation: `A .gom file whose base name ends in "__internal_test" is refused
before compilation. gom test writes the compiler-internal test half
of x.gom as x__internal_test.go, so accepting x__internal_test.gom
would make the user-owned natural output path collide with that
compiler-owned file. Rename the test source; ordinary x_test.gom files
are supported test-only sources.`,
		Example: `// x__internal_test.gom — refused: rename it to x_test.gom or another
// non-reserved test-only source name`,
	},

	{
		Code:     "E0006",
		Severity: SeverityError,
		Title:    "existing public member references a hidden type",
		Phase:    PhaseDriver,
		Spec:     "7",
		Explanation: `A member that was explicitly public in the prior interface now has a
typed public surface referencing a same-package type hidden from that
interface. Emitting the declaration would make the generated interface file
ill-typed, while omitting the member would silently change the existing API.
Regeneration therefore stops without updating the interface file. Expose the
referenced type as a public or abstract interface member, or remove the
referencing member's public declaration so positive-only absence hides it,
then run gom info again.`,
		Example: `fn use_hidden (h: Hidden) -> Int`,
	},

	{
		Code:     "E0101",
		Severity: SeverityError,
		Title:    "syntax error",
		Phase:    PhaseSyntax,
		Explanation: `The parser encountered a token that cannot appear at this position
— the generic fallback for inputs that do not match the grammar
(docs/grammar.ebnf). The structured data carries the found token and,
when known, the set of expected tokens. Frequent causes are a "{"
placed on the line after a control-expression head (the newline rules
of spec section 1.5 require it on the same line, as in Go), a match arm
whose "->" starts a new line, and characters such as "?", "!", "&" or
"#" that are not Gom tokens.`,
		Example: `fn f (x: Int) -> Int =
  if x > 0
  { x }            // "{" must stay on the condition's line (spec 1.5)
  else { 0 }`,
	},
	{
		Code:     "E0102",
		Severity: SeverityError,
		Title:    "unterminated string literal",
		Phase:    PhaseSyntax,
		Explanation: `A string literal was not closed by a '"' on the same line, or a
"${" interpolation inside it was never closed by a "}". Multi-line
strings do not exist; write an explicit escape or concatenate.`,
		Example: `let msg = "hello, world`,
	},
	{
		Code:     "E0103",
		Severity: SeverityError,
		Title:    "unterminated block comment",
		Phase:    PhaseSyntax,
		Explanation: `A "/*" comment was not closed by "*/" before the end of the file.
Block comments do not nest.`,
		Example: `/* this comment is never closed
let x = 1`,
	},
	{
		Code:     "E0104",
		Severity: SeverityError,
		Title:    "invalid escape sequence",
		Phase:    PhaseSyntax,
		Explanation: `The backslash sequence in a character or string literal is not one
of the escapes the lexer accepts (docs/grammar.ebnf section 2.3).
Supported escapes include \n, \t, \r, \0, \\, \', \", \$, \uXXXX and
\u{X...}.`,
		Example: `let s = "column\qvalue"`,
	},
	{
		Code:     "E0105",
		Severity: SeverityError,
		Title:    "invalid byte in literal",
		Phase:    PhaseSyntax,
		Explanation: `A string or character literal contains a byte that cannot appear
in generated Go source: an invalid UTF-8 byte, or the NUL byte. Both
would be emitted verbatim and rejected by the Go toolchain, so the
literal is refused at lex time. Write an escape instead: \0 for NUL
and \uXXXX or \u{X...} for code points — source text must be valid
UTF-8, so arbitrary bytes cannot be spelled in a literal.`,
		Example: `let s = "<0xEB>"`,
	},

	{
		Code:     "E0106",
		Severity: SeverityError,
		Title:    "reserved word used as a name",
		Phase:    PhaseSyntax,
		Spec:     "1.8",
		Explanation: `A keyword of the language appears where a binding name is
expected — a function, let, type, parameter, pattern, import alias,
or "as" name. Reserved words cannot name bindings; pick another
identifier. The full keyword list is spec section 1.8.`,
		Example: `fn send () -> Unit = ignore 1`,
	},

	{
		Code:     "E0201",
		Severity: SeverityError,
		Title:    "undefined name",
		Phase:    PhaseResolve,
		Spec:     "2",
		Explanation: `The name does not resolve to any variable, constructor, type, or
module in scope. This also covers the label punning form "~name",
which is defined to reference a variable of the same name (spec
section 2.7): "~to" without a variable named "to" reports "undefined
variable ` + "`to`" + `". The same code covers wrong-kind uses that
have no legitimate reading, in either direction of the value/type
divide — a module name in expression or callee position reports
"` + "`fmt` is a module, not a value" + `", and a value-level name
used where a type was written (a parameter annotation spelling a
variable or a Go member function) reports "` + "`Ptr` is a func, not a type" + `"
— the checker emits that one, resolution the rest — rather than an
arity diagnostic derived from the func's signature.

When a resolved module or operation table has no such member, the
diagnostic also suggests table members at optimal string alignment
distance 1 (at most three) in a note and in data.candidates, filtered
to member kinds usable at the reference position. A bare
undefined value name likewise suggests visible variables, functions,
constructors, and builtins at distance 1, after shadowing deduplication
and filtering out hidden, test-only, non-value, and very short names.
Constructor candidates are additionally limited to those whose owning
type is visible at the reference position when the constructor carries
owner metadata.
An unresolved module qualifier can instead suggest an importable
standard-library short name: an exact match is reported as a forgotten
import, and a distance-1 match as a typo. When the package is not
already imported, the leading candidate carries a safe fix inserting
its default short-name import. The fix preserves the formatter's
canonical import ordering and leading line-comment ownership; it is
withheld across ambiguous block-comment boundaries or when the existing
import run is not canonically sorted. Alias insertion and Go-package
search are outside the fix.`,
		Example: `transfer alice ~to ~amount: 100   // error when no variable
                                    // named "to" is in scope`,
	},
	{
		Code:     "E0202",
		Severity: SeverityError,
		Title:    "duplicate definition",
		Phase:    PhaseResolve,
		Spec:     "11",
		Explanation: `Two top-level definitions in one package use the same name.
Definitions marked @test share the package namespace, so a test
definition may not reuse the name of an ordinary definition either
(spec section 11.3).`,
		Example: `fn area (s: Shape) -> Float = ...
fn area (s: Shape) -> Float = ...   // duplicate`,
	},
	{
		Code:     "E0203",
		Severity: SeverityError,
		Title:    "cannot resolve import",
		Phase:    PhaseResolve,
		Spec:     "8",
		Explanation: `An "import" declaration names a package that cannot be loaded:
a Gom package whose .gomi is missing or unreadable, or a Go package
that the toolchain cannot find. Symbols inside an importable Go
package that Gom cannot represent are reported separately (E0501);
"import go" itself succeeds for them (spec section 8.5).

For an unresolved "import go", the diagnostic conservatively classifies
common toolchain failures as "missing_module", "missing_go_sum",
"no_such_package", or "no_go_module". When the class has a standard
remediation, the first line names it and structured data carries
"fix_command" — for example "go get <package>" for a missing module or
"go mod download <module>" for a missing checksum. Data also carries
"module_root", "module_path", "require_state", "go_sum_state", and
"underlying_error" (the raw go list output). Classification is only
for common exact Go output shapes; unknown output is preserved raw and
left unclassified.

Export data produced by a newer Go toolchain than the one that built the
gom binary is classified as "export_data_version_mismatch". The first
line names the next action, and structured data carries it as
"next_action": use a gom binary built with the producing Go version or
newer, or rerun with GOTOOLCHAIN pinned to the compiler's Go version when
the module permits that toolchain. Data carries the raw decoder panic
text as "underlying_error" with the module context above. Only pkgbits'
exact too-new-version panic shape is recovered this way; other importer
panics remain internal compiler failures.

Every failure that leaves the imported package's member table
unavailable also carries data "dependent_inference": "unavailable" and a
note directing the reader to fix the import before downstream type
errors. Type inference depending on those missing member signatures is
staged behind the import diagnostic, so E0407/E0510 caused only by that
absence are suppressed. Hole/spread placement errors that depend on the
missing callee's kind or variadic shape (E0504/E0505) are likewise
staged; independent E0201/E0401 and conversion errors whose types are
already determined still report normally.

For an unresolved plain "import" of a Gom package, the diagnostic uses
loader-specific classes instead: "missing_gomi" and "unreadable_gomi"
when the package directory/interface file is the problem,
"not_in_module_graph" when no module in the build list owns the import
path, "module_graph_unavailable" when go list -m itself fails, and
"no_go_module" when there is no enclosing Go module. Data carries
"module_root", "module_path", "package_dir", "underlying_error", and a
human-oriented "next_action"; a main-module package with .gom sources
also carries "fix_command" such as "gom info lib". Raw loader/toolchain
errors remain in "reason"/"underlying_error" and unusual shapes stay
unclassified.`,
		Example: `import go "example.com/no/such/pkg"`,
	},
	{
		Code:     "E0204",
		Severity: SeverityError,
		Title:    "unknown attribute",
		Phase:    PhaseSyntax,
		Spec:     "1",
		Explanation: `An "@name" attribute other than the defined ones was used.
The parser owns the closed attribute vocabulary and rejects unknown
attributes during parsing (docs/grammar.ebnf section 1).`,
		Example: `@memo
fn fib (n: Int) -> Int = ...`,
	},

	{
		Code:     "E0301",
		Severity: SeverityError,
		Title:    "non-exhaustive match",
		Phase:    PhasePattern,
		Spec:     "4",
		Explanation: `The match arms do not cover every value of the scrutinee type.
The diagnostic lists up to five counterexample patterns
("missing_patterns" in the structured data) and usually offers a
placeholder fix that adds arms with "todo ()" bodies. Arms with guards
never count toward exhaustiveness: a guarded arm covers nothing the
checker can rely on. Patterns over infinite types (Int, String) need
a wildcard or variable arm.`,
		Example: `fn is_some (o: Option Int) -> Bool =
  match o {
    Some _ -> true
    // None is not covered
  }`,
		Relaxable: true,
	},
	{
		Code:     "E0302",
		Severity: SeverityError,
		Title:    "unreachable match arm",
		Phase:    PhasePattern,
		Spec:     "4",
		Explanation: `The arm can never match: earlier arms already cover every value
it would accept. Guarded arms are exempt — a guard may fail, so the
arm can still be reached. Remove the arm or reorder it before the
arms that shadow it.`,
		Example: `match o {
  _ -> 0
  Some x -> x   // unreachable: the wildcard already covers Some x
}`,
		Relaxable: true,
	},
	{
		Code:     "E0303",
		Severity: SeverityError,
		Title:    "refutable pattern in an irrefutable position",
		Phase:    PhasePattern,
		Spec:     "4",
		Explanation: `Positions that must always bind — the left side of "let" and
"for ... in", and function parameters — accept only irrefutable
patterns (spec section 1.1.5): variables, wildcards, tuples, record
destructuring, and single-constructor types. A pattern that can fail
(a constructor of a multi-variant type, a literal, a non-empty list)
must be matched with "match" instead.`,
		Example: `let Some x = option_value   // Some can fail; use match`,
	},
	{
		Code:     "E0304",
		Severity: SeverityError,
		Title:    "or-pattern alternatives bind different variables",
		Phase:    PhasePattern,
		Spec:     "4",
		Explanation: `Every alternative of an or-pattern ("p | q") must bind the same
set of variables with the same types, so the arm body sees identical
bindings whichever alternative matched. Give the differing variables
the same name and type, or split the arm.

To compare the bindings, run "gom inspect hover --loc FILE:LINE:COL --json"
at the same-named variable binding in each alternative. A result from a
failed compile is best-effort ("compile_ok" is false).`,
		Example: `match s {
  Circle r | Rect w h -> ...   // r vs w, h: different bindings
}`,
	},
	{
		Code:     "E0305",
		Severity: SeverityError,
		Title:    "non-exhaustive select (retired)",
		Phase:    PhasePattern,
		Retired:  true,
		Explanation: `This code was reserved for a select-specific exhaustiveness
check. It is retired and will never be reassigned: select receive
arms bind Option values and branch in their bodies with ordinary
match expressions, so coverage is reported by E0301 instead
(decisions/2026-11-01-select-receive-arms.md).`,
	},

	{
		Code:     "E0306",
		Severity: SeverityError,
		Title:    "type-test arm on a non-interface scrutinee",
		Phase:    PhaseCheck,
		Spec:     "4",
		Explanation: `A "p : T" or "_ : T" match arm is a Go type assertion: it asks
which concrete type the value inside an interface actually carries.
That only means something when the scrutinee is an interface —
"Go.Any" (the empty interface) or a named Go interface type. On an
ordinary type the answer is already known at compile time, so the
arm is either redundant or a mistake.

To inspect the subject type, run "gom inspect hover --loc FILE:LINE:COL --json"
at the match scrutinee rather than an arm binder. A result from a failed
compile is best-effort ("compile_ok" is false).`,
		Example: `match n {   // n : Int — already known
  s : String -> s
  _ -> "?"
}`,
	},
	{
		Code:     "E0307",
		Severity: SeverityError,
		Title:    "illegal arm in a type-test match",
		Phase:    PhaseCheck,
		Spec:     "4",
		Explanation: `Once a match contains a type-test arm its scrutinee is an
interface value, and every arm must fit the Go type-switch shape:
"type-test" arms (name : T / _ : T), then one catch-all ("_" or a
plain variable) as the last arm. Literal, constructor and composite
patterns cannot appear, the catch-all must come last, a concrete
target must be able to implement the subject interface, and guards
("if cond") are not supported on type-test matches yet — a Go type
switch cannot fall through to a later case.

To inspect the interface or tested type, run "gom inspect hover --loc FILE:LINE:COL --json"
at the scrutinee or at the type occurrence in an arm. A result from a
failed compile is best-effort ("compile_ok" is false).`,
		Example: `match x {   // x : Go.Any
  s : String -> s
  Some _ -> "ctor"   // mixed patterns are not allowed
  _ -> "?"
}`,
	},
	{
		Code:     "E0308",
		Severity: SeverityError,
		Title:    "type-test match missing catch-all",
		Phase:    PhaseCheck,
		Spec:     "4",
		Explanation: `The scrutinee can hold any Go value, so the type-test arms can
never cover every possibility — including a nil interface. A
catch-all arm ("_" or a plain variable) must come last; it also
decides what nil does.

To inspect the interface type that makes coverage impossible, run
"gom inspect hover --loc FILE:LINE:COL --json" at the scrutinee. A result
from a failed compile is best-effort ("compile_ok" is false).`,
		Example: `match x {   // x : Go.Any
  s : String -> s
  // missing: _ -> ...
}`,
		Relaxable: true,
	},
	{
		Code:     "E0309",
		Severity: SeverityError,
		Title:    "duplicate type-test arm",
		Phase:    PhaseCheck,
		Spec:     "4",
		Explanation: `Two arms test the same emitted Go type — the second can never
match. Types are compared by their Go representation, not their
Gom spelling: "Char" and "Int32" are the same "case int32", and
"rune" and "byte" spellings are their aliases.

To compare the duplicate tests, run "gom inspect hover --loc FILE:LINE:COL --json"
at the type occurrence in each arm. A result from a failed compile is
best-effort ("compile_ok" is false).`,
		Example: `match x {   // x : Go.Any
  c : Char -> "char"
  i : Int32 -> "i32"   // int32 again
  _ -> "?"
}`,
	},

	{
		Code:     "E0401",
		Severity: SeverityError,
		Title:    "type mismatch",
		Phase:    PhaseCheck,
		Explanation: `The generic unification failure: an expression's inferred type
cannot be made equal to the type its context requires. This covers
wrong operand and argument types, arms of if/match/select that
disagree, "|?>" pipelines whose value or step is not a matching
Result, and Go assignments that violate the interop typing rules.
The structured data carries the expected and actual types. When a
named/raw Go collection conversion is compared structurally and the
mismatch is in an element, key, or value type, those fields keep the inner
failing pair while data.expected_collection and data.actual_collection carry
the outer collection pair; the same pair appears in a collection conversion
context note. Two narrow parenthesization mistakes also carry repair notes:
an over-applied unit argument after a zero-argument selector function whose
type is embedded in the callee result points out the parentheses needed for
a selector call argument, and an application followed by an immediately
adjacent positive numeric literal (for example "f x -1") that solves to a
function type points out the parentheses needed for a negative argument.
A simple positional application of a stdlib function in the finite
stdlib-label migration table that supplies at least one rewritten positional
slot carries one recovery note on the first E0401 at the application
itself or one of its top-level argument spans when the missing labels are
a plausible cause. The note points at
"gom fix -migration=stdlib-labels FILE|DIR..." and the structured data carries "migration" and the resolved "function". Already
labeled calls, spreads, holes, over-application, local shadowing, and the
pipeline List.append shape the finite rewrite cannot repair do not carry
that note.
When the expected type comes directly from a let or return
annotation, or from a record field declaration whose declared type contains
no type parameter of the declaring type, the diagnostic also labels that
annotation or field
declaration as "expected type declared here". The same label follows the
expected type through if/match arms, including block tail expressions on
that path; independent mismatches inside an arm (for example an operator
constraint) do not receive it. Numeric-literal constraint failures such as
"expected a numeric type, got String" do not receive it either, because the
annotation or field declaration is not the constraint source.

To inspect the inferred type at the mismatch, run "gom inspect hover --loc FILE:LINE:COL --json"
at the operand, argument, or subexpression rather than the enclosing
expression. A result from a failed compile is best-effort ("compile_ok"
is false).`,
		Example: `let x = 1 + "a"`,
	},
	{
		Code:     "E0402",
		Severity: SeverityError,
		Title:    "non-Unit expression in a block",
		Phase:    PhaseCheck,
		Spec:     "1.1",
		Explanation: `Every expression in a block except the last one must have type
Unit (spec section 1.1.2); a non-Unit value produced mid-block is a
compile error because silently dropping results hides bugs. To
discard a value deliberately, write "ignore e". The diagnostic
offers a safe fix that wraps the statement in "ignore (...)" —
the discard the code already performs, made explicit — which
"gom fix" applies (spec section 12 item 5). If the dropped value is
a function and the next statement in the same block starts on a later,
more deeply indented line, the diagnostic adds a note suggesting "|>"
or parentheses for an application that was meant to span lines. The
note is only a hint; indentation does not change Gom's meaning.`,
		Example: `fn main () -> Unit = {
  let xs = [1, 2, 3]
  List.map double xs   // computed and dropped: write "ignore (...)"
  ()
}`,
	},
	{
		Code:     "E0403",
		Severity: SeverityError,
		Title:    "missing else branch",
		Phase:    PhaseCheck,
		Spec:     "1.1",
		Explanation: `"else" may be omitted only when the "if" branch has type Unit
(spec section 1.1.3). An if expression that produces a value must
provide both branches.`,
		Example: `let sign = if x > 0 { 1 }   // needs "else { ... }"`,
	},
	{
		Code:     "E0404",
		Severity: SeverityError,
		Title:    "missing labeled argument",
		Phase:    PhaseCheck,
		Spec:     "2",
		Explanation: `The callee declares a labeled required argument ("~name: T")
that the call does not supply. Labeled arguments may be written in
any order but may not be omitted; partial application supplies some
labels now and leaves the rest in the resulting function type.
Because a partially applied Gom call is a legal function value,
E0404 currently fires only for Go callees — a Go call never curries,
so every declared labeled parameter must be supplied (see
docs/problems/2026-11-02-gom-missing-label-is-partial.md for the
Gom-side wording question).

To see the callee's full labeled signature, run "gom inspect hover --loc FILE:LINE:COL --json"
at the callee member name (for example "Copy" in "io.Copy"), not the
module qualifier. A result from a failed compile is best-effort
("compile_ok" is false).`,
		Example: `extern go "io" {
  fn Copy (~dst: Writer) (~src: Reader) -> Result Int64 GoError
}

io.Copy ~src: f   // ~dst: is missing — a Go call cannot be partial`,
	},
	{
		Code:        "E0405",
		Severity:    SeverityError,
		Title:       "duplicate labeled argument",
		Phase:       PhaseCheck,
		Spec:        "2",
		Explanation: `The same label was supplied twice in one call.`,
		Example:     `transfer alice ~to: bob ~to: carol ~amount: 100`,
	},
	{
		Code:     "E0406",
		Severity: SeverityError,
		Title:    "unknown label",
		Phase:    PhaseCheck,
		Spec:     "2",
		Explanation: `The call passes a "~name:" argument that the callee does not
declare. Check the spelling against the function's signature (or the
.gomi entry for imported functions).

To see the labels the callee accepts, run "gom inspect hover --loc FILE:LINE:COL --json"
at the callee member or callee expression. A result from a failed
compile is best-effort ("compile_ok" is false).`,
		Example: `transfer alice ~to: bob ~amont: 100   // ~amont is not declared`,
	},
	{
		Code:     "E0407",
		Severity: SeverityError,
		Title:    "type annotation required",
		Phase:    PhaseCheck,
		Spec:     "3.3",
		Explanation: `Arithmetic operators are overloaded over the built-in numeric
types and are resolved to a concrete type at the end of type checking
(spec section 3.3). When nothing fixes the type, the compiler asks
for an annotation rather than guessing.

An ambiguous record literal is another form of this error: several
record types own the written fields. Its diagnostic points at up to
five candidate record declarations with secondary labels and carries
every candidate in data.candidates as {name, qual}; extra candidates
are counted in a note. The diagnostic also points out the direct
escape hatch: write the record type before the literal, as in
TypeName { field = ... }.`,
		Example: `let x = read_number () + 1   // + stays ambiguous: annotate x`,
	},
	{
		Code:     "E0408",
		Severity: SeverityError,
		Title:    "labeled call on an unresolved function type",
		Phase:    PhaseCheck,
		Spec:     "2",
		Explanation: `A call that uses labels requires the callee's type to be known
at the call site (spec section 2.1), because labels are part of the
function type. When the callee's type is still a type variable, add a
type annotation.

To confirm what is known about the callee, run "gom inspect hover --loc FILE:LINE:COL --json"
at the callee expression. An unresolved type variable confirms that an
annotation is needed; a result from a failed compile is best-effort
("compile_ok" is false).`,
		Example: `fn apply f = f ~to: 1   // the type of f is unknown here`,
	},
	{
		Code:     "E0409",
		Severity: SeverityError,
		Title:    "== applied to a type without structural equality",
		Phase:    PhaseCheck,
		Spec:     "3.3",
		Explanation: `"==" is structural equality and can only be used on types that
contain no function (spec section 3.3); equality of type variables is
not allowed in v1. The same restriction applies to assert_eq in
tests (spec section 11.4).

To inspect the operand type that contains a function or type variable,
run "gom inspect hover --loc FILE:LINE:COL --json" at either operand of
"==". A result from a failed compile is best-effort ("compile_ok" is
false).`,
		Example: `(fn x -> x) == (fn x -> x)`,
	},
	{
		Code:     "E0410",
		Severity: SeverityError,
		Title:    "try in a function that does not return Result",
		Phase:    PhaseCheck,
		Spec:     "6",
		Explanation: `"try e" escapes to the innermost enclosing function (fn
definition, lambda, or test block) by returning the error from it, so
that function's return type must be "Result _ e" (spec section 6.2).
"go { ... }" is not a function boundary — see E0702.

To inspect the full Result type, run "gom inspect hover --loc FILE:LINE:COL --json"
at the callee or declaration that produces the Result, not at the "try"
expression itself. A result from a failed compile is best-effort
("compile_ok" is false).`,
		Example: `fn parse (s: String) -> Int =
  try strconv.Atoi(s)   // parse must return Result Int GoError`,
	},
	{
		Code:     "E0411",
		Severity: SeverityError,
		Title:    "try error type does not match the function's error type",
		Phase:    PhaseCheck,
		Spec:     "6",
		Explanation: `The error type of the tried Result must equal the error type of
the enclosing function's return type (spec section 6.2): a function
returning "Result a GoError" cannot try a "Result b MyError" without
converting the error first.

To compare the error types, run "gom inspect hover --loc FILE:LINE:COL --json"
at the callee or declaration that produces the Result, not at the "try"
expression itself. A result from a failed compile is best-effort
("compile_ok" is false).`,
		Example: `fn f () -> Result Unit MyError = {
  try strconv.Atoi(s)   // GoError is not MyError
  Ok ()
}`,
	},
	{
		Code:     "E0412",
		Severity: SeverityError,
		Title:    "unbound type variable",
		Phase:    PhaseCheck,
		Spec:     "3.3",
		Explanation: `A type variable in a "let" annotation has nothing to bind it:
type variables quantify over a declaration — a "fn" signature, a type
declaration, or a generalized top-level "let" — and a "let" whose
pattern is not a bare name, whose right-hand side is not a syntactic
value, or that sits inside a function body cannot introduce them
(spec section 3.3, value restriction). Declare the variable on the
enclosing signature or remove it from the annotation.`,
		Example: `fn f () -> Unit = {
  let x : a = ()   // a is not bound by f's signature
  ()
}`,
	},
	{
		Code:     "E0413",
		Severity: SeverityError,
		Title:    "record type contains itself by value",
		Phase:    PhaseCheck,
		Explanation: `A record's Go representation is a struct whose
fields are stored inline, so a field whose type expands back to the
same record — directly or through a cycle of records — describes an
infinitely large value, which Go rejects as an invalid recursive
type. Recursion is still allowed across representations that box
their payload: sum-type variants (sealed interfaces), function
types, and the reference-shaped builtins List, Ref, Ptr, Array,
Go.Slice, Go.Map, and the channel types.`,
		Example: `type Point = {x: Point}   // use a sum type or {f: () -> Point}`,
	},
	{
		Code:     "E0414",
		Severity: SeverityError,
		Title:    "division by a constant zero",
		Phase:    PhaseCheck,
		Spec:     "3.3",
		Explanation: `The right operand of "/" or "%" is a constant
expression that evaluates to zero, so the operation can only fail —
and the emitted Go would not even compile, because Go rejects a
division whose divisor is a constant zero. For the integer types the
diagnostic fires whenever the divisor is constant, dividend or not:
Go rejects "x / 0" even though x is a variable. For Float, division
by zero yields the IEEE values +Inf, -Inf and NaN at run time, so
"x / 0.0" stays legal and only a constant dividend makes it an error
("10.0 / 0.0"). Constant expressions are the forms that emit Go
constants: numeric literals, unary "-", the arithmetic operators
over them, and type ascriptions — named constants and calls are not
folded.`,
		Example: `fn f () -> Int = 10 / 0   // the divisor is a constant zero`,
	},
	{
		Code:     "E0415",
		Severity: SeverityError,
		Title:    "file-local type shadows a builtin the construct needs",
		Phase:    PhaseCheck,
		Spec:     "3.1",
		Explanation: `A file-local "type" declaration may reuse a builtin type's
name — "type Result", "type Option", "type List", "type Int" — and
then shadows the builtin completely (spec section 3.1): every
unqualified use of the name in the file denotes the local
declaration. Constructs that specifically need the builtin — "try"
and "|?>" (Result), the builtin constructors Some/None/Ok/Err, list
literals and list patterns (List), a select receive arm's bind
(Option), comparisons and "if" conditions (Bool), literals and
numeric constraints (the scalar builtins), and signatures supplied
from outside the file that mention the name — are reported here,
because the builtin is unreachable inside the file.`,
		Example: `type Result = | Ok Int | Err String

fn f () -> Int = try compute ()   // try unwraps the builtin Result`,
	},
	{
		Code:     "E0416",
		Severity: SeverityError,
		Title:    "recursive call instantiates a type parameter at a growing type",
		Phase:    PhaseCheck,
		Spec:     "3.3",
		Explanation: `A recursive call — directly or through a cycle of
generic functions — instantiates a type parameter at a strictly
larger type: the call inside "fn wdepth (w: W a)" passes "W (List a)"
to wdepth's "a". The emitted Go generics would need an unbounded
set of instantiations (A, List[A], List[List[A]], …), which the Go
compiler rejects as an instantiation cycle, so the program is
diagnosed here. Renaming the parameters — "f (x: a) (y: b)" calling
"f y x" — stays legal: the instantiation set is still finite.`,
		Example: `type W a = | WLeaf a | WNode (W (List a))

fn wdepth (w: W a) -> Int =
  match w { WLeaf x -> 0; WNode inner -> wdepth inner + 1 }   // wdepth at W (List a)`,
	},

	{
		Code:     "E0417",
		Severity: SeverityError,
		Title:    "literal overflows its type",
		Phase:    PhaseCheck,
		Spec:     "3.3",
		Explanation: `An integer or float literal must be representable by the
static type at its own position — the same rule Go applies to the
constant the generated code emits. A literal typed Int or Int64
must fit int64; Int32 or Char must fit int32; Float must be a
representable float64. A literal that is the direct operand of a
unary "-" is judged with the sign, so -9223372036854775808 is a
legal Int64 while 9223372036854775808 alone is not. A literal that
is the direct operand of "Go.conv" is judged at the conversion's
target type, since the emitted "T(lit)" is a constant conversion
to T — a float literal operand at an integer target must be
integer-valued and in range ("int32(1.5)" is rejected while
"int32(2.0)" is legal, matching Go's constant-conversion rule).`,
		Example: `let n : Int32 = 3000000000   // does not fit int32`,
	},
	{
		Code:     "E0418",
		Severity: SeverityError,
		Title:    "spread argument is not a record",
		Phase:    PhaseCheck,
		Spec:     "2",
		Explanation: `A "~.." argument spreads a record's fields across the callee's
labeled parameters by name, so its value must be a record. Lists,
tuples, and other values have no named fields to spread.

To inspect the value being spread, run "gom inspect hover --loc FILE:LINE:COL --json"
at the expression after "~..". A result from a failed compile is
best-effort ("compile_ok" is false).`,
		Example: `move ~..[1, 2]   // a list has no fields — pass a record`,
	},

	{
		Code:     "E0419",
		Severity: SeverityError,
		Title:    "`Scope` value escapes its scope",
		Phase:    PhaseCheck,
		Spec:     "6.1",
		Explanation: `A Scope handle minted by Scope.run/Scope.run_result may not
outlive the body that received it. The rule has two halves:

1. Type positions — Scope is legal only as a parameter's leaf
   type or inside a function type's argument side. Return types,
   fields, variant payloads, containers (Ref/Array/List/maps),
   let annotations and ascription targets may not mention it.
2. Use sites — the handle, an alias bound to it, or a closure
   capturing it may be used only where the callee cannot retain the
   argument. Returning it, spawning it (Task.spawn, go {}),
   passing it to a Go function or an unmarked parameter, or storing
   it in a cell/constructor is rejected. Go callees always retain;
   Gom callees are judged by inferred non-escaping parameters
   (exported as //gom:noescape directives in the package's
   .gomi).`,
		Example: `fn bad_ret (s: Scope) -> Scope = s      // returning the handle
fn bad (s: Scope) -> Task Unit =
    Task.spawn (fn () -> Scope.defer s (fn () -> ()))   // captured`,
	},

	{
		Code:     "E0420",
		Severity: SeverityError,
		Title:    "invalid @method declaration",
		Phase:    PhaseCheck,
		Spec:     "8.9",
		Explanation: `An @method fn declares a Go method on a record type of this
package: its first parameter is the receiver. In an implementation
the receiver must be a record type declared here (a generic record
is rejected — Go methods cannot take type parameters). In a .gomi
interface the receiver may instead be a bare abstract type: the
declaration is the contract that the hidden implementation is such
a record. The return type may be Result T GoError (it emits the
(T, error) pair — any other Result payload has no interface
counterpart), and @method cannot combine with @extern.

One special case is a one-field record whose emitted Go type has an
interface or pointer underlying type. Go methods cannot use either
receiver base. This restriction is part of the one-field record
representation contract: use a multi-field record wrapper (a second
real field when one exists, otherwise a documented marker/dummy field).
The pointer check follows one-field defined-type chains and transparent
aliases, and rejects a named Go type only when the go/types oracle
proves pointer underlying. Instantiated generic named types are judged
at their generic origin. A one-field record whose underlying is a
foreign abstract type is rejected too: even the implementation compile
cannot prove that the hidden type is not an interface.`,
		Example: `@method
fn (w: Greeter) hello () -> String = "hi"   // Greeter must be a local record`,
	},

	{
		Code:     "E0421",
		Severity: SeverityError,
		Title:    "type members emit the same Go name",
		Phase:    PhaseCheck,
		Spec:     "5",
		Explanation: `Two fields or methods of one type claim the same Go member
identifier. Record fields, variant payload fields, and @method
forwarding methods share Go's per-type member namespace when the
generated representation is a struct, so a collision makes the
generated package fail to compile. Rename the Gom field or method,
or give one @method a distinct verbatim GoName. Positional variant
payload slots use V0, V1, ... and can collide with a named field
whose exported spelling is the same.`,
		Example: `type R = {foo_bar: Int, fooBar: Int}   // both emit FooBar`,
	},

	{
		Code:     "E0501",
		Severity: SeverityError,
		Title:    "Go symbol cannot be represented in Gom",
		Phase:    PhaseGoImport,
		Spec:     "8.5",
		Explanation: `The Go package is importable, but this symbol's signature uses
types Gom cannot represent (unsafe.Pointer, constrained generic type
constructors, unsupported generic constraints, an instantiated receiver
whose method set cannot be reconstructed at the Go boundary, and so on)
and is therefore not exposed (spec section 8.5). The structured data
carries the reason. An extern declaration can override the imported
signature when a representable view exists.`,
		Example: `import go "unsafe"
let p = unsafe.Pointer(x)   // unsafe.Pointer is not a Gom type`,
	},
	{
		Code:     "E0502",
		Severity: SeverityError,
		Title:    "method call on a Gom value",
		Phase:    PhaseCheck,
		Spec:     "8.1",
		Explanation: `Go-style method calls "x.M(args)" are only valid on values of Go
types (spec section 8.1.3); Gom types have no methods. Call the
corresponding Gom function instead.

To inspect whether the receiver is a Go type or a Gom type, run
"gom inspect hover --loc FILE:LINE:COL --json" at the receiver expression
before the method selector. A result from a failed compile is best-effort
("compile_ok" is false).`,
		Example: `shape.Area()   // write: area shape`,
	},
	{
		Code:     "E0503",
		Severity: SeverityError,
		Title:    "implicit numeric conversion not allowed (retired)",
		Phase:    PhaseCheck,
		Retired:  true,
		Explanation: `This code was reserved for a dedicated implicit numeric
conversion diagnostic. It is retired and will never be reassigned:
numeric conversion violations are reported by the ordinary type
mismatch diagnostic E0401, and explicit conversions use Go.conv
(spec sections 8.1 and 8.4).`,
	},
	{
		Code:     "E0504",
		Severity: SeverityError,
		Title:    "misplaced _ placeholder",
		Phase:    PhaseCheck,
		Spec:     "8.2",
		Explanation: `"_" as a call argument is the partial-application placeholder
(spec section 8.2): it is allowed only inside a Go function call and
at most once per call. In patterns and let bindings "_" is the
wildcard, which is a different feature.`,
		Example: `strings.Repeat(_, _, 3)   // only one _ is allowed`,
	},
	{
		Code:     "E0505",
		Severity: SeverityError,
		Title:    "misplaced spread",
		Phase:    PhaseCheck,
		Spec:     "8.1",
		Explanation: `A spread "..xs" expands a list in place. It appears in three
positions and is always the last element: a list literal ([x, ..xs]
is cons), a list pattern ([x, ..rest] binds the tail), and the last
argument of a variadic Go call (fmt.Println(..xs), spec section
8.1.4). Anywhere else — mid-argument, mid-literal, or a non-list
operand — is this diagnostic. In a Go call the spread must also
supply the variadic parameter alone: f("tag:", ..xs) shares the
"...any" parameter with the written "tag:" and has no Go spelling.`,
		Example: `fmt.Println(..xs, "end")   // the spread must be last
fmt.Println("tag:", ..xs)  // and must own the variadic tail alone
[1, ..xs, 2]               // the literal tail must be last too`,
	},
	{
		Code:     "E0506",
		Severity: SeverityError,
		Title:    "unsupported generic constraint",
		Phase:    PhaseCheck,
		Spec:     "8.5",
		Explanation: `Gom can call a generic Go function or method only when every
type parameter's constraint is any, comparable, a supported structural
constraint, or an admitted union (spec section 8.5). A union may be
type-parameter-free, or it may use the limited exact slice/callback/
instantiated-named shapes that mention another type parameter. Method-set
constraints, intersections, approximate mixed unions, and type parameters
inside map, channel, array, struct, or interface terms have no Gom-side
meaning. Wrap the call behind an extern binding or a Go helper.`,
		Example: `ui.ForMap xs row   // a type parameter inside a map union term is unsupported`,
	},
	{
		Code:     "E0507",
		Severity: SeverityError,
		Title:    "invalid Go.conv conversion",
		Phase:    PhaseCheck,
		Spec:     "8.4",
		Explanation: `"Go.conv e : T" is checked against Go's conversion rules (spec
section 8.4): it works for converting between a named type and its
underlying type or between numeric types, but not for conversions Go
itself would reject.

To inspect the conversion boundary, run "gom inspect hover --loc FILE:LINE:COL --json"
at the conversion operand or the target type occurrence. A result from a
failed compile is best-effort ("compile_ok" is false).`,
		Example: `Go.conv "abc" : Int   // String is not convertible to Int`,
	},
	{
		Code:     "E0508",
		Severity: SeverityError,
		Title:    "type argument does not satisfy a Go constraint",
		Phase:    PhaseCheck,
		Spec:     "8.5",
		Explanation: `A generic Go function or method constraint is checked against
the generated Go representation of the type argument (spec section 8.5).
For "comparable", lists, arrays, maps, slices, functions, and Gom type
variables (which instantiate as "any") are not comparable; records and
tuples are comparable only when every field is. Union terms match their
exact generated Go type, including type arguments of instantiated
generic named types. Mixed exact union terms are checked after the
call's solved type arguments are substituted into the constraint; a Gom
List is the named list.List type in a type argument, so it does not
satisfy an anonymous []T exact term. Exact raw int terms require the
boundary-only Go.Int spelling; ordinary Int is int64-shaped. Wrap the
call behind an extern binding or a Go helper, or choose a satisfying
type argument.

To inspect the type that failed the constraint, run "gom inspect hover --loc FILE:LINE:COL --json"
at the offending argument or explicit type argument. A result from a
failed compile is best-effort ("compile_ok" is false).`,
		Example: `cmp.Or [1, 2] [3]   // List Int is not comparable`,
	},
	{
		Code:     "E0509",
		Severity: SeverityError,
		Title:    "extern signature does not match the Go member",
		Phase:    PhaseCheck,
		Spec:     "8.4",
		Explanation: `An "extern" entry must name an exported function of the Go
package the block overrides, and its declared signature must be a
redeclaration the Go signature can support: same parameter count and
view-compatible parameter types, and a result declaration the result
shape admits. A raw Go.Slice/Go.Map spelling also pairs with a named Go
collection whose whole underlying matches, with invariant elements — the
same backing-sharing conversion ordinary value positions use. Result
shapes admit — Option over a (T, bool) comma-ok pair, a *T result, or
a lone error (Option GoError reads nil as None); Result over
(T, error) — Result (Option T) GoError admitted when the first
result is nil-able (*T or error); a lone error also takes
Result Unit GoError (the default view) or GoError itself — the
never-nil claim, enforced by a panic check at the call boundary;
a tuple over any other two-result shape
(spec section 8.4). The compiler's standard bindings — errors.New and
fmt.Errorf as GoError, errors.Join and errors.Unwrap as Option
GoError — apply through this same admission, so an extern can also
redeclare them back to their type-derived default.

To inspect the declared extern view, run "gom inspect hover --loc FILE:LINE:COL --json"
at the extern entry's parameter or result type occurrence. A result from
a failed compile is best-effort ("compile_ok" is false).`,
		Example: `extern go "flag" {
  fn Lookup (name: Int) -> Option (Ptr Flag)   // error: name is String
}`,
	},

	{
		Code:     "E0510",
		Severity: SeverityError,
		Title:    "Go.funcN argument is not an admissible function",
		Phase:    PhaseCheck,
		Spec:     "8.8",
		Explanation: `The explicit Gom fn → Go func adapter "Go.funcN" takes
exactly one function value whose parameter count flattens to N
(curried "A -> B -> R" counts as 2; "Go.func0" takes a "Unit -> R"
thunk). A non-function argument, a labeled parameter, the wrong
arity, or a parameter/result carrying a Gom-only type (Option,
user ADTs, tuples) — a type the section-8.5 boundary table cannot
bridge — is rejected. The produced "Go.FuncN" is compared to the
expected one on raw views; a mismatch there is E0401. Generic Go callee
inference through that comparison is also rejected when a callback result's
"Option" payload of a method-bearing interface flows into a type parameter
that the callee result exposes as a direct payload — a direct "T", a
direct element of a plain multi-result tuple, or a direct payload inside a
trailing-error "Result" — whether that type argument is still being inferred
or was bound earlier. The instantiated
unwrapped payload cannot recover the "Option" wrap a concrete
interface-payload boundary would carry.

To inspect the callback's arity and parameter/result types, run
"gom inspect hover --loc FILE:LINE:COL --json" at the function argument
passed to "Go.funcN". A result from a failed compile is best-effort
("compile_ok" is false).`,
		Example: `let h = Go.func2 (fn w r -> ())
// E0510 if a param/result is a Gom-only type or the arity ≠ 2`,
	},

	{
		Code:     "E0511",
		Severity: SeverityError,
		Title:    "invalid field assignment target",
		Phase:    PhaseCheck,
		Spec:     "8.3",
		Explanation: `Field assignment "ptr.Field = v" is legal only for an
exported field of a "Ptr T" handle where T is a named Go struct
(spec section 8.3) — the write lands on the pointed-to struct. Every
other shape is rejected: a bare variable, a record or Ref field, an
unexported Go field, a package member, or a field reached through a
non-pointer receiver — a write to a value copy would silently drop
the effect.

To inspect the receiver type, run "gom inspect hover --loc FILE:LINE:COL --json"
at the receiver prefix before ".Field" (the "ptr" in "ptr.Field"), not
the assignment statement as a whole. A result from a failed compile is
best-effort ("compile_ok" is false).`,
		Example: `let b : Ptr SliceBox = Ptr.new ()
b.N = 5   // ok — N is an exported field of SliceBox
b = other // E0511 — the target must be ptr.Field`,
	},

	{
		Code:     "E0512",
		Severity: SeverityError,
		Title:    "invalid @extern let or //gom:embed directive",
		Phase:    PhaseCheck,
		Spec:     "8.10",
		Explanation: `An "@extern let name : T" declares a package variable
supplied by hand-written Go, or generated by the compiler when a
"//gom:embed <patterns>" comment rides directly above it — the
directive emits "//go:embed" + "var name <T>". The annotation is
required. A //gom:embed variable's type must be one //go:embed
admits: String, "Go.Slice Byte", or a named Go type such as
embed.FS — and the directive needs at least one file pattern
(spec section 8.10).`,
		Example: `//gom:embed hello.txt
@extern let hello : String   // emits //go:embed hello.txt + var hello string
@extern let bad : Int        // E0512 — Int is not an embed-admissible type`,
	},
	{
		Code:     "E0513",
		Severity: SeverityError,
		Title:    "Go.nil on a non-nil-able type",
		Phase:    PhaseCheck,
		Spec:     "8.6",
		Explanation: `Go.nil produces nil for any nil-able Go type — pointers,
channels, Go.Slice, Go.Map, Go.Any, GoError, Go.FuncN, and named Go types
whose underlying can hold nil (os.DirEntry, sort.IntSlice). The
result type is solved from context; when it settles to a type that
cannot hold nil — Int, a record, a sum type — Go.nil is E0513. An
unsolved type stands under E0407 instead.`,
		Example: `let p : Ptr Int = Go.nil ()    // ok — pointers are nil-able
let n : Int = Go.nil ()        // E0513 — Int cannot hold nil`,
	},
	{
		Code:     "E0514",
		Severity: SeverityError,
		Title:    "invalid Go.try_as ascription",
		Phase:    PhaseCheck,
		Spec:     "8.3",
		Explanation: `Go.try_as is the only extraction surface out of Go.Any
(decision 2026-11-24-go-any-extraction). It takes exactly one
operand of type Go.Any and the ascription target must be
"Option T" over a concrete type — Go.Any itself, type parameters,
and unsolved metavariables are refused as T.

    Go.try_as x : Option Int   // ok — comma-ok assertion
    Go.try_as x : Option Go.Any // E0514 — T must be concrete
    Go.try_as i : Option Int   // E0514 — i is not Go.Any

To inspect both sides of the extraction, run "gom inspect hover --loc FILE:LINE:COL --json"
at the operand and at the ascription target type. A result from a failed
compile is best-effort ("compile_ok" is false).`,
	},

	{
		Code:     "E0515",
		Severity: SeverityError,
		Title:    "malformed record field struct tag",
		Phase:    PhaseCheck,
		Spec:     "3",
		Explanation: `A record field may carry a Go struct tag — a backtick
raw string after the field type, emitted verbatim next to the field
the way Go spells "Name string" plus a tag. The tag must be
space-separated key:"value" pairs with non-empty keys, like Go's own
reflect.StructTag surface — e.g. json:"name" is fine but json name
is not.`,
	},
	{
		Code:     "E0516",
		Severity: SeverityError,
		Title:    "unsupported implicit defined function type conversion (retired)",
		Phase:    PhaseLower,
		Retired:  true,
		Explanation: `This code was reserved for the former gap in which a raw Go
func value could not implicitly reach a method-less defined function
type inside a container — commonly one element of a variadic option
parameter. It is retired and will never be reassigned: Gom now emits
that implicit conversion. Method-bearing defined function types still
use explicit "Go.conv <value> : <defined function type>"
(decisions/2026-12-16-defined-func-implicit-conversion.md).`,
	},
	{
		Code:     "E0601",
		Severity: SeverityError,
		Title:    "missing .gomi interface file",
		Phase:    PhaseIface,
		Spec:     "7",
		Explanation: `Every library package (anything but "package main") must have
exactly one .gomi interface file that declares its public API (spec
section 7.4). "gom info" generates a draft from the inferred
signatures.`,
	},
	{
		Code:     "E0602",
		Severity: SeverityError,
		Title:    "disallowed declaration in .gomi",
		Phase:    PhaseIface,
		Spec:     "7",
		Explanation: `A .gomi file may contain only type declarations, function and
constant signatures, and /// doc comments (spec section 7.1). It
contains no expressions: signatures describe the interface, the .gom
files provide the implementation.`,
	},
	{
		Code:     "E0603",
		Severity: SeverityError,
		Title:    "implementation does not match .gomi",
		Phase:    PhaseIface,
		Spec:     "7",
		Explanation: `The package's definitions must agree with the signatures in its
.gomi: same names, same argument shapes (including labels), same
types up to type-variable renaming (spec section 7.6). Either fix the
implementation or update the interface.`,
	},
	{
		Code:     "E0604",
		Severity: SeverityError,
		Title:    "stray .gomi interface file",
		Phase:    PhaseIface,
		Spec:     "7",
		Explanation: `A package has exactly one .gomi, named "<package>.gomi"
(spec section 7.4): a file whose name does not match the package it
sits with is stray. Rename or remove it. Several .gomi files for one
package name are stray too — merge their declarations into one.`,
	},
	{
		Code:     "E0605",
		Severity: SeverityError,
		Title:    "conflicting package declaration",
		Phase:    PhaseResolve,
		Explanation: `The .gom files of one directory compile into one Go package
(docs/decisions/2026-11-05-package-compilation-unit.md): the files
compiled together as a unit must declare the same "package" name,
like Go's own "found packages a and b" rule. Rename the clause or
move the file to its own directory.`,
		Example: `// a.gom declares "package shapes"
// b.gom:
package ops    // conflicting package declaration`,
	},

	{
		Code:     "E0606",
		Severity: SeverityError,
		Title:    "package import cycle",
		Phase:    PhaseResolve,
		Explanation: `Gom packages may not import each other in a cycle — through
their .gom files, transitively, or back to the importing package —
because the generated Go packages would not build ("import cycle not
allowed"). The same applies to a cycle through .gomi files alone:
the interfaces can never be ordered for loading, so the loader
detects the re-entry and reports the same path. A .gomi edge that
closes toward a package whose load is not in progress is not a
cycle — interface imports never become generated Go imports. Break
the loop by moving the shared declarations into a third package
both sides import. Because neither member table can be ordered for
loading, the diagnostic carries data "dependent_inference": "unavailable"
and downstream signature-dependent inference errors are staged behind the
cycle in the same way as an unresolved import.`,
		Example: `// a/a.gom: import "example.com/m/b"
// b/b.gom: import "example.com/m/a"
// import cycle: example.com/m/a -> example.com/m/b -> example.com/m/a`,
	},

	{
		Code:     "E0607",
		Severity: SeverityError,
		Title:    "member emits a colliding Go name",
		Phase:    PhaseIface,
		Explanation: `The .gomi surface must name members whose generated Go
identifiers do not collide. Generated code claims package-scope
names deterministically — type names verbatim, then values by
emitted base — and a member that loses emits a suffixed name
(Foo1) an importing package cannot spell: "lib.foo" compiles to
"lib.Foo", the other claimant's name. Rename either member so the
emitted names differ (docs/decisions/
2026-11-05-exported-value-vs-type-name.md).`,
		Example: `// lib.gomi:  let foo : Foo
// lib.gom:   type Foo and let foo — "foo" would emit Foo1`,
	},

	{
		Code:     "E0608",
		Severity: SeverityError,
		Title:    "decls emit the same Go name",
		Phase:    PhaseCodegen,
		Spec:     "5",
		Explanation: `Two declarations claim the same package-scope Go
identifier verbatim — both would emit it, and the generated package
does not compile, so the build refuses to write it. Type names emit
their capitalized Gom spelling unchanged, and sum-type variants emit
Type_Ctor structs with no escape hatch: type Foo_Bar and type
FooBar both emit "FooBar", and variants Some_Opt and SomeOpt of T
both emit "T_SomeOpt". The .gomi-member case is E0607; this error
is the same collision among declarations a .gomi does not name,
plus the implicit members (variant structs) E0607 cannot see.
Rename one side so the emitted names differ. A pair colliding
across member files reports at each file's own decl.`,
		Example: `type Foo_Bar = {x: Int}
type FooBar = {y: Int}   // both emit "type FooBar"`,
	},

	{
		Code:     "E0609",
		Severity: SeverityError,
		Title:    "method emits a different Go name than the interface",
		Phase:    PhaseIface,
		Explanation: `A .gomi member declared with @method (or @method(GoName))
fixes the Go method name callers see — verbatim for the parenthesized
form, the ExportName derivation otherwise. The implementing fn must
emit that same name: rename the fn, add or change its @method
argument, or update the .gomi. A member declared without @method
imposes no name contract.`,
		Example: `// iface: @method(ServeHTTP) fn (h: Handler) serve (w) (r) -> Unit
// impl:   @method fn (h: Handler) serve (w) (r) -> Unit   // emits Serve`,
	},

	{
		Code:     "E0610",
		Severity: SeverityError,
		Title:    "positive-only regeneration cannot preserve the interface",
		Phase:    PhaseIface,
		Spec:     "7",
		Explanation: `Regenerating an existing .gomi may update the signature of an
existing public member from the implementation, but it must not silently
drop that member, lose or rename a @method contract, or turn an abstract
type transparent because its type-parameter shape changed. It also
refuses to treat an uncompileable or package-mismatched existing .gomi
as an empty public surface. Repair the implementation member or the
existing interface, or deliberately edit the .gomi public contract
before regenerating.`,
	},

	{
		Code:     "E0611",
		Severity: SeverityError,
		Title:    "private claim migration cannot verify the public API (retired)",
		Phase:    PhaseIface,
		Spec:     "7",
		Retired:  true,
		Explanation: `"gom info --drop-private-claims" was the finite migration helper for legacy private claims. The helper is retired together with //gom:private: positive-only absence is now the only hidden-visibility contract, and ordinary regeneration drops retired claim lines. This code is kept only so old diagnostics remain explainable.

Historically, "gom info --drop-private-claims" had to leave the semantic public
API identical while removing only private claims. Verification compares
the compiled before/after interfaces by member set, signatures, arity,
method contracts, type parameter shape, and type abstraction, plus the
//gom:noescape and //gom:result-notaint contracts that comments carry to
importers. This error means the prior interface could not be verified,
the migrated interface could not be compiled for comparison, or one of
those public contracts would change; the update stopped instead of
writing it. Compile diagnostics from the broken interface are emitted
with this error. Restore a valid interface or correct the implementation
contract before rerunning the migration. Positive-only contract
violations such as a missing public member stop earlier as E0610.`,
	},

	{
		Code:     "E0701",
		Severity: SeverityError,
		Title:    "go block must produce Unit",
		Phase:    PhaseCheck,
		Spec:     "10",
		Explanation: `"go { e }" starts a goroutine and has type Unit, so e must have
type Unit (spec section 10.1) — a value produced by a goroutine would
be silently lost. Return results through a channel or Task.`,
		Example: `go { compute x }   // if compute returns a value it is lost`,
	},
	{
		Code:     "E0702",
		Severity: SeverityError,
		Title:    "try escapes across a go boundary",
		Phase:    PhaseCheck,
		Spec:     "6",
		Explanation: `A "go { ... }" block is not a function boundary (spec section
6.3): a "try" written directly inside it would escape to the enclosing
function — across a goroutine boundary — which is an error. Wrap the
body in a lambda or use Task.spawn so the try has a function to
escape to inside the goroutine.`,
		Example: `go { let r = try fetch url }   // use: go { (fn () -> { ... }) () }`,
	},
	{
		Code:     "E0703",
		Severity: SeverityError,
		Title:    "multiple default arms in select",
		Phase:    PhaseCheck,
		Spec:     "10",
		Explanation: `A select expression may contain at most one "default ->" arm,
matching Go's select.`,
		Example: `select {
  r <- jobs -> handle r
  default -> 0
  default -> 1   // only one default is allowed
}`,
	},
	{
		Code:     "E0704",
		Severity: SeverityError,
		Title:    "select receive arm must bind a variable or _",
		Phase:    PhaseCheck,
		Spec:     "10",
		Explanation: `The left side of a select receive arm "x <- ch" may only be a
variable or "_" (spec section 10.5) — every arm maps one-to-one onto a
Go select case, so a destructuring pattern cannot be decided there.
Match on the received "Option a" value in the arm's body instead.`,
		Example: `select {
  Some job <- jobs -> work job   // write: r <- jobs -> match r { ... }
}`,
	},
	{
		Code:     "E0705",
		Severity: SeverityError,
		Title:    "empty select",
		Phase:    PhaseCheck,
		Spec:     "10",
		Explanation: `A select expression requires at least one arm. The empty form
"select {}" would lower to Go's "select {}", which blocks forever —
hardly ever the intent, and never a value-producing expression.`,
		Example: `fn poll () -> Int = select {}   // write at least one arm`,
	},
	{
		Code:     "E0801",
		Severity: SeverityError,
		Title:    "invalid test body type",
		Phase:    PhaseCheck,
		Spec:     "11",
		Explanation: `A test declaration's block must have type Unit or
"Result Unit e" (spec section 11.1); returning Err fails the test and
any other type is rejected. When the invalid body is exactly the
negative-literal application shape ("assert_eq x -1", parsed as binary
minus) and that shape also produces the corresponding E0401 note, E0801
repeats the same parenthesization note so the first diagnostic points at
the repair.`,
		Example: `test "doubling" { 1 + 1 }   // Int is not Unit or Result Unit e`,
	},
	{
		Code:     "E0802",
		Severity: SeverityError,
		Title:    "@test definition referenced from non-test code",
		Phase:    PhaseResolve,
		Spec:     "11",
		Explanation: `Definitions marked @test live in a test-only scope: they can be
referenced only from test declarations and other @test definitions
(spec section 11.3), and they never appear in the package's .gomi.
Declarations in _test.gom are test-only too. An extern go
override there is different because it is only a signature view:
references from test-only files use it, while production files keep
the raw Go member instead of receiving E0802 for that overlay.`,
		Example: `@test
fn helper () -> Int = 1

fn prod () -> Int = helper ()   // helper is test-only`,
	},
	{
		Code:     "E0803",
		Severity: SeverityError,
		Title:    "assert outside test code",
		Phase:    PhaseCheck,
		Spec:     "11",
		Explanation: `assert and assert_eq are test oracles, not ordinary validation or
error-handling forms. They compile to test-assertion calls that need
the *testing.T a generated test function binds, so they may appear
inside a test block or inside a test-only helper function, which
receives the caller's test context implicitly (spec section 11.2).
Use Result for input/state validation in ordinary code; use todo for
an unfinished hole, and reserve panic for Go-boundary or
representation-contract failures. snapshot stays test-block-only
because its namespace is the enclosing test declaration.`,
		Example: `test "ok" {
  assert (1 + 1 == 2)
}

fn prod () -> Unit = assert true   // no test function binds t`,
	},
	{
		Code:     "E0804",
		Severity: SeverityError,
		Title:    "test context captured by fixture initializer",
		Phase:    PhaseCheck,
		Spec:     "11",
		Explanation: `A test helper that asserts (or reaches an asserting helper)
receives *testing.T as a hidden parameter at each call. A top-level
@test let initializer has no test context unless it is a lambda-let
that the ordinary binding rule emits as a function declaration;
other initializers cannot capture that helper as a function value.
Call the helper from a test block or another test helper instead,
or keep the fixture free of assertion helpers.`,
		Example: `@test
fn check (x: Int) -> Unit = assert_eq x x

@test
let check1 = check 1   // no test context exists in a package initializer`,
	},

	{
		Code:     "E0901",
		Severity: SeverityError,
		Title:    "lowering invariant violated",
		Phase:    PhaseLower,
		Explanation: `A contract between the type checker and the lowering phase —
or inside the Core IR lowering produced — was violated: malformed
call information, an unbound or twice-bound symbol, a decision tree
that cannot enumerate its subject's type, or a finding of the Core
validator on generated IR. This is compiler-bug evidence (the E9004
of the desugaring side), not a mistake in the .gom program — see
docs/problems/2026-11-02-lower-input-contract-gaps.md.`,
	},
	{
		Code:     "E0902",
		Severity: SeverityError,
		Title:    "recursive call is not in tail position",
		Phase:    PhaseLower,
		Spec:     "1.1",
		Explanation: `A function marked "@tailrec" requires every self-recursive call
to sit in tail position — the position whose value is the function's
result, reached only through block tails, if/match/select arm
results, and the outermost application of a "|>" or "<|" pipeline.
Anything that consumes the call's result — an operand position, a
"let" binding, a "for" body, "try", "|?>", or a nested lambda —
takes it out of tail position, as does a call inside a nested fn.
Calls inside "go { ... }" are exempt: the goroutine runs on a fresh
stack. Move the call to the result position or drop the attribute.`,
		Example: `@tailrec
fn f (n: Int) -> Int =
  if n <= 0 { 0 } else { f (n - 1) + 1 }   // the call feeds "+"`,
	},
	{
		Code:     "E0903",
		Severity: SeverityError,
		Title:    "function marked @tailrec is used as a value",
		Phase:    PhaseLower,
		Spec:     "1.1",
		Explanation: `Inside its own body, a function marked "@tailrec" may not be
referenced as a value: an alias such as "let g = f" turns "g x" into
a call through a variable, which the tail-call conversion cannot
recognize, so constant stack can no longer be proven. Passing the
function to other code is still allowed *outside* its own body.
Call the function directly instead of aliasing it, or drop the
attribute.`,
		Example: `@tailrec
fn f (n: Int) -> Int = {
  let g = f                       // g is an alias, not a direct call
  if n <= 0 { 0 } else { g (n - 1) }
}`,
	},
	{
		Code:     "E0904",
		Severity: SeverityError,
		Title:    "@tailrec function is mutually recursive",
		Phase:    PhaseLower,
		Spec:     "1.1",
		Explanation: `Go has no general tail-call optimization, so a cycle of
direct references "f -> g -> f" — calls, function values, or
package-level "let" bindings holding one, all of which can be
applied — grows the stack even when every call is in tail position;
only a self-recursive function compiles to a loop. The check follows
only references the compiler can resolve statically: recursion
routed through a function value it cannot see into — a parameter
fed back into the recursion, a returned function — is outside the
"@tailrec" guarantee. The structured data names one other
declaration on the cycle ("through") and the reference path
("path"). Break the cycle — inline one side or restructure the
recursion — or drop the attribute.`,
		Example: `@tailrec
fn even (n: Int) -> Bool = if n == 0 { true } else { odd (n - 1) }

fn odd (n: Int) -> Bool = if n == 0 { false } else { even (n - 1) }`,
	},
	{
		Code:     "E0905",
		Severity: SeverityError,
		Title:    "@tailrec function has no self-call in tail position",
		Phase:    PhaseLower,
		Spec:     "1.1",
		Explanation: `"@tailrec" asserts that the function is tail-recursive, so a
marked function must contain at least one self-recursive call the
compiler can convert to a loop iteration — a call in tail position.
The report covers the shapes where nothing converts: no self-call
at all, every self-call hidden behind a value or an alias (E0903 or
E0904 names the escape route), or every self-call inside a "go"
body — spawned calls are exempt from the position rule but run on
another stack, so no loop is emitted for them. A misplaced call
that simply sits outside tail position is reported as E0902
instead. Remove the attribute or add a convertible recursive
call.`,
		Example: `@tailrec
fn answer () -> Int = 42   // no self-call anywhere`,
	},
	{
		Code:     "E0906",
		Severity: SeverityError,
		Title:    "equality comparator expansion exceeds budget",
		Phase:    PhaseLower,
		Explanation: `"==" on a composite type emits one generated comparator
function per distinct operand type. A generic type whose expansion
keeps growing — a self-application like "type W a = {next: List (W (W a))}",
where each level instantiates a *larger* type — needs an unbounded
set, so lowering stops at the budget and reports here instead of
hanging. Degrading the comparison to the reflect.DeepEqual fallback
is not done silently: that reading diverges from "==" on shared
backing stores (NaN, alias cycles).`,
		Example: `type W a = {next: List (W (W a))}
fn eq (x: W Int) (y: W Int) -> Bool = x == y   // no finite comparator set`,
	},

	{
		Code:     "E0907",
		Severity: SeverityError,
		Title:    "package-level initialization cycle",
		Phase:    PhaseLower,
		Spec:     "5.1",
		Explanation: `Package-level "let" bindings initialize eagerly in dependency
order, following the same rule Go applies to "var" declarations:
a binding's initializer must wait for every variable the
initializer — or a function body the initializer references —
mentions. When the bindings form a cycle no order exists, and the
generated Go could not compile.

A function value stored inside an aggregate is the usual culprit.
When the bound function is a plain reference to a local "fn" —
"let (f, _) = (g, 0)" — the compiler emits a named wrapper calling
"g" directly, which removes the dependency. The diagnostic
therefore means one of the remaining shapes: a cycle through a
non-function binding, through an element the compiler cannot trace
to a function (a call, a conditional, a variable holding the
aggregate), or through a lambda that mentions its own binding.
Restructure by referencing the function inside a function body
rather than binding the value.`,
		Example: `fn g (n: Int) -> Int = x + n
let (f, x) = (g, 41)   // tuple -> g -> x -> tuple: no valid init order`,
	},

	{
		Code:     "E9001",
		Severity: SeverityError,
		Title:    "construct not supported by the evaluator",
		Phase:    PhaseEval,
		Explanation: `The typed-AST evaluator (internal/eval) — the tree-walking
interpreter the semantics-comparison harness checks generated Go
against (design.md section 7) — does not implement this construct in
its current scope. Reported for "go"/"select" expressions, "for"
over non-List iterables, "Go.conv" ascriptions, misplaced holes and
spreads, Ref/Array/Ptr/Chan/Task values, unknown builtins, module
members in expression position, and Go calls for which no host
function was bound (eval.NewHostFunc). This is a limitation of the
interpreter, not a rule of the language: the same program may compile
and run through the Go backend.`,
		Example: `go { ping () }   // goroutines are outside the evaluator's scope`,
	},
	{
		Code:     "E9002",
		Severity: SeverityError,
		Title:    "no match arm accepted the value",
		Phase:    PhaseEval,
		Spec:     "8.6",
		Explanation: `Every arm of a match rejected the scrutinee value at run time.
In a checked program the pattern checker guarantees coverage, so
this means a contract-violating value — a nil or malformed ADT
value produced by Go code — reached the match, which the spec
defines as a panic naming the type (spec section 8.6). On a
hand-built typed AST it can also mean the arms genuinely do not
cover the value.`,
	},
	{
		Code:     "E9003",
		Severity: SeverityError,
		Title:    "panic during evaluation",
		Phase:    PhaseEval,
		Explanation: `A Gom-level panic surfaced as a diagnostic instead of a Go
panic: "todo ()" was reached (spec section 12 item 5), "assert" or
"assert_eq" failed (spec section 11.4), an invalid variant value
was matched, a division or modulo by zero was evaluated, or a host
function raised a Go panic. The message carries the panic text.`,
		Example: `let x = todo ()   // panic: todo reached`,
	},
	{
		Code:     "E9004",
		Severity: SeverityError,
		Title:    "evaluator or compiler invariant violated",
		Phase:    PhaseEval,
		Explanation: `A broken invariant inside the evaluator or the typed AST it
consumes: an unbound symbol, a non-function applied, a pattern
typed as irrefutable that failed anyway, a "try" escaping with no
enclosing function boundary, malformed literal text, and similar.
This indicates a bug in gom itself — or a malformed hand-built AST
in a test — not a mistake in the .gom program.`,
	},
	{
		Code:     "E9005",
		Severity: SeverityError,
		Title:    "test returned Err",
		Phase:    PhaseEval,
		Spec:     "11",
		Explanation: `A "test" declaration's body evaluated to "Err e", which fails
the test (spec section 11). The structured data carries the test
name ("test") and the rendered result ("value").`,
		Example: `test "round-trip" {
  try decode input   // an Err here fails the test
  ()
}`,
	},
	{
		Code:     "E9006",
		Severity: SeverityError,
		Title:    "evaluation resource budget exhausted",
		Phase:    PhaseEval,
		Explanation: `The evaluator stopped because it crossed a resource budget:
it reduced more expression nodes than the step budget set with
eval.SetMaxSteps, or it nested more function calls than the
call-depth budget (eval.SetMaxDepth, default 50000). The budgets
are a harness device (the eval-vs-compiled differential test): a
tree-walking interpreter cannot be timed out from outside, so a
diverging program — unbounded recursion, a very long loop — is
cut off structurally instead of growing the Go stack without
limit; the depth bound additionally keeps the fatal goroutine
stack ceiling unreachable. It does not mean the program is wrong,
only that it did not finish within the bound.`,
	},

	{
		Code:     "W0003",
		Severity: SeverityWarning,
		Title:    "unusable `//gom:allow` code",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `A "//gom:allow <code>" directive named a code that is
not registered, or one that is registered but not relaxable. Only
codes carrying the relaxable flag (E0301, E0302) may be demoted to
warnings — a directive naming another code would pretend the
compile succeeded on unsound input, so it is left at error severity
and this warning reports the unusable line instead of ignoring it.
Malformed or code-less directives warn the same way.`,
		Example: `//gom:allow E0401   // E0401 is not relaxable
let x : Int = "a"`,
	},

	{
		Code:     "W0004",
		Severity: SeverityWarning,
		Title:    "unknown `//gom:` directive",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `A line comment uses a "//gom:" directive head outside the
closed vocabulary known to this toolchain. Unknown directives are warnings
in main-module sources because they are often spelling mistakes, but they
can also be metadata written by a newer toolchain. The compiler does not
guess a meaning for the line. Fix the spelling when it is a typo; when the
directive comes from newer generated output, use a toolchain that
understands it. External dependency interfaces ignore unknown directives
for forward compatibility.`,
		Example: `//gom:mutabl X
type X = { x: Int }`,
	},

	{
		Code:     "W0005",
		Severity: SeverityWarning,
		Title:    "stale private claim kept a member hidden (retired)",
		Phase:    PhaseDriver,
		Spec:     "7",
		Retired:  true,
		Explanation: `Historically, a "//gom:private <declaration>" claim was exact:
regeneration kept hiding the member only while its canonical declaration
was unchanged. This warning meant the implementation declaration drifted.
Private claims are retired now: they have no effect, ordinary positive-only
regeneration drops them, and W0013 is the live diagnostic. This entry is
kept only so old output remains explainable.`,
		Example: `//gom:private fn helper (x: Int) -> Int

fn helper (x: Int) (trace: Bool) -> Int = x`,
	},

	{
		Code:     "W0006",
		Severity: SeverityWarning,
		Title:    "private claim contradicts a public declaration (retired)",
		Phase:    PhaseDriver,
		Spec:     "7",
		Retired:  true,
		Explanation: `Historically, this warning meant the prior interface contained
both an explicit public declaration and a "//gom:private <declaration>"
claim for the same member. The public declaration won and the contradictory
claim was dropped. Private claims are retired now: they have no effect,
ordinary positive-only regeneration drops them, and W0013 is the live
diagnostic. This entry is kept only so old output remains explainable.`,
		Example: `//gom:private fn helper (x: Int) -> Int

fn helper (x: Int) -> Int`,
	},

	{
		Code:     "W0007",
		Severity: SeverityWarning,
		Title:    "public type draft references a private type (retired)",
		Phase:    PhaseDriver,
		Spec:     "7",
		Retired:  true,
		Explanation: `This code was emitted when ordinary regeneration drafted a new
public type that referenced a same-package type hidden by a private claim.
Positive-only regeneration does not draft new public types for an existing
interface, so this diagnostic is no longer emitted. Existing public members
whose drifted signatures reference hidden types are rejected as E0006.`,
		Example: `//gom:private type Hidden

type Exposed =
  | ExposedHidden Hidden`,
	},

	{
		Code:     "W0008",
		Severity: SeverityWarning,
		Title:    "private claims were dropped (retired)",
		Phase:    PhaseIface,
		Spec:     "7",
		Retired:  true,
		Explanation: `Historically, "gom info --drop-private-claims" removed a
package's private claims after verifying public API identity and emitted
this toolchain-floor warning. The migration helper is retired together
with private claims. Positive-only absence remains the hiding contract,
and v0.1.1 or older must still not regenerate such an interface because
it can treat omitted members as new and mass-publish them. This entry is
kept only so old output remains explainable.`,
	},

	{
		Code:     "W0009",
		Severity: SeverityWarning,
		Title:    "ineffective `//gom:` directive placement",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `A known "//gom:" directive appears where this toolchain cannot
apply it: a .gomi-only interface directive in a .gom source, a .gom-only
source directive in a .gomi, a Go-shim directive in Gom source, a detached
comment, or a directive above the wrong kind of declaration. The compiler
does not guess the intended attachment because interface metadata can change
visibility, escape analysis, or type interpretation. Move the directive to
the file kind and declaration it belongs to, or remove it. Positive-only
interface regeneration preserves a detached or wrong-target interface
directive verbatim for repair; a wrong-file-kind directive is not interface
metadata and is not preserved.`,
		Example: `//gom:noescape helper 0
fn helper (f: Int -> Int) -> Int = f 1   // noescape belongs in .gomi`,
	},

	{
		Code:     "W0010",
		Severity: SeverityWarning,
		Title:    "malformed `//gom:` directive payload",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `A known interface directive has a payload this toolchain cannot use:
missing fields, a non-numeric or negative parameter index, the wrong number
of fields, or a guard name that does not match the declaration it rides on.
The malformed line is ignored rather than interpreted approximately, but
positive-only interface regeneration preserves it verbatim for repair. Fix
the payload or remove the line. In a handwritten adjustment, keep the guard
name identical to the following declaration.`,
		Example: `//gom:noescape twice nope
fn twice (f: a -> a) (x: a) -> a   // index must be decimal`,
	},

	{
		Code:     "W0011",
		Severity: SeverityWarning,
		Title:    "unusable `//gom:role-method` claim",
		Phase:    PhaseDriver,
		Spec:     "7",
		Explanation: `"//gom:role-method <name>" is a visibility-changing interface
claim: the named package-level function is hidden and exposed only through
its receiver's method set. It is therefore guarded. The claim is unusable
when it has no name, rides on a declaration that is not @method, or names a
different function than the following declaration. Fix the spelling or the
placement. Positive-only regeneration preserves the malformed claim verbatim,
but does not apply its intended package visibility until the claim is fixed.`,
		Example: `//gom:role-method fir
@method
fn (s: Shooter) fire (n: Int64) -> Int64   // guard must be "fire"`,
	},

	{
		Code:     "W0012",
		Severity: SeverityWarning,
		Title:    "legacy positional stdlib call can use migrated labels",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `"gom fix -migration=stdlib-labels" uses this code on its
applied messages when it rewrites a simple positional call to one of the
stdlib functions whose public signature gained labels. The rewrite is
derived from the resolved callee identity, not from the spelling of the
source text, so local shadowing is not rewritten. The migration mode is
opt-in and finite; this warning is not part of a normal "gom check"
stream.`,
		Example: `let xs = List.append [1] [2]`,
	},

	{
		Code:     "W0013",
		Severity: SeverityWarning,
		Title:    "retired `//gom:` directive is dropped",
		Phase:    PhaseDriver,
		Spec:     "12",
		Explanation: `"//gom:abstract" and "//gom:private" are retired interface
compatibility directives. A bare abstract "type T" is now the only
abstractness contract, and positive-only absence is the only hidden
member visibility contract. The retired lines have no effect and are not
carried when "gom info" regenerates an interface. One warning per
interface file is enough; its data.directives lists the retired heads.
Remove the lines; do
not replace it with an unknown directive, because unknown directives are
preserved for forward compatibility.`,
		Example: `//gom:private fn helper (x: Int) -> Int

fn public (x: Int) -> Int`,
	},

	{
		Code:     "W0501",
		Severity: SeverityWarning,
		Title:    "Go call receives a copied List where mutation may be expected",
		Phase:    PhaseLint,
		Spec:     "8.5",
		Explanation: `A Go function whose signature returns Unit can only matter
through a side effect — and when one of its parameters is a Gom List
(Go's []T), the boundary hands it a copy (spec section 8.5), so a
callee whose contract is to mutate the slice in place — sort.Strings
is the canonical example — has no observable effect. The lint fires
on that combination: a Unit-result Go call whose argument crosses
the boundary by copy — a List argument (including ..xs spreads into
variadic parameters and a List into an extern-declared Go.Slice
parameter) or a Go.Slice argument the checker materialized into a
List first. A bare Go.Slice reaches its []T slot verbatim — the
extern Go.Slice parameter, a ..gs spread, a ...[]T element — so
those stay silent. Read-only []T consumers never return Unit, so
the shape keeps false positives rare (signal.Notify is the known
one — the warning is advisory either way). Compiler-known non-mutating
helpers such as rt.RefSet are excluded. A callee owner can also declare
the narrower contract in the Go doc comment:
"//gom:slice-nonmutating items" means the named slice parameter is not
mutated in place, so copied slices passed to that parameter stay silent;
unknown or malformed names fail closed back to the warning. The
directive is read only from concrete Go function/method implementations;
.gomi files and Go interface method declarations do not propagate it, so
an interface-valued call keeps the warning even when the interface method
comment carries the directive. To let Go mutate the data, pass a Go.Slice
binding declared through extern instead.`,
		Example: `import go "sort"
let xs = ["b", "a"]
sort.Strings xs   // the copy is sorted; xs is unchanged`,
	},
	{
		Code:     "W0502",
		Severity: SeverityWarning,
		Title:    "errors.As target cannot satisfy Go's contract",
		Phase:    PhaseLint,
		Spec:     "8.4",
		Explanation: `errors.As requires its target argument to be a non-nil
pointer whose element type either implements error or is an
interface type — anything else panics at run time, a contract Go's
type system does not express. The derived signature
(GoError, Go.Any) -> Bool accepts every argument, so the lint
warns on the provable violations: a non-Ptr argument, a literal
Ptr.nil, or a Ptr over a concrete shape that is neither an
interface nor able to implement error (builtin concrete types,
function and tuple types, declared records). Named Go types stay
silent — a *T over a Go error type is the intended spelling and
the checker cannot disprove it cheaply.`,
		Example: `import go "errors"
let target = Ptr.new () : Ptr Int   // *int implements no error
errors.As e target                  // W0502 — panics at run time`,
	},
	{
		Code:     "W0503",
		Severity: SeverityWarning,
		Title:    "Unit-result pointer method call discards a temporary receiver",
		Phase:    PhaseLint,
		Spec:     "8.1",
		Explanation: `A Go method with a pointer receiver can also be selected on a
value receiver in Go when that value is addressable. Gom method calls keep
that fallback, but lowering materializes a non-addressable receiver into a
fresh temporary variable so the generated Go compiles. If the method returns
Unit and mutates that receiver, the mutation reaches only the temporary and
cannot be observed after the call.

The lint fires for that shape: a Unit-result Go method call whose declared
receiver is *T and whose receiver expression is temporary — for example a
factory call or a field selected through a temporary root. A method value
captured from such a receiver also warns when it is called through a simple
let-alias chain; the warning points at the original receiver capture and is
reported once per captured method value. Binding the value first, calling
through a field of a bound value, or using a package variable keeps the
mutation observable and stays silent. Methods returning a value stay silent
because the result may have been computed after observing the mutation;
methods on Ptr T stay silent because the pointer already denotes shared
pointee state.

The warning is heuristic because the signature cannot tell whether the
method really mutates its receiver or has another useful side effect. If the
call is intentional, bind the receiver explicitly or ignore the warning.`,
		Example: `counter.New ().Inc ()   // W0503 — Inc mutates only the temporary

let inc = counter.New ().Inc
inc ()                          // W0503 — the method value captured a temporary

let c = counter.New ()
c.Inc ()                        // mutation remains observable through c`,
	},
	{
		Code:     "W0601",
		Severity: SeverityWarning,
		Title:    "decls emit the same Go name (retired)",
		Phase:    PhaseCodegen,
		Retired:  true,
		Explanation: `Retired in favor of E0608: a verbatim
double-claim of an emitted name makes the generated package
uncompilable, so it is an error and withholds the output rather
than a warning on broken Go. The code is retired and will never
be reassigned.`,
	},
	{
		Code:     "W0602",
		Severity: SeverityWarning,
		Title:    "decl emits a suffixed Go name after a collision",
		Phase:    PhaseCodegen,
		Spec:     "5",
		Explanation: `A declaration loses its predicted emitted name to
another claimant and is emitted with a numeric suffix — fn my_fn
and fn myFn both want "myFn"; the later claimant emits "myFn1".
The generated Go still compiles, but a user spelling the package's
ABI — an importer, a .gomi, "go test -run TestX" — names the name
they expected, not the name the collision left. Test functions
count too: a decl emitting "TestX" evicts test "x" to "TestX2".
Same-named tests deduplicating among themselves, and generated
helpers (gomEqN) losing their stems, are silent — only
user-visible members warn. Rename either side so the predicted
names differ; the listing "gom dump -phase=emit" shows every
emitted name.`,
		Example: `fn myFn () -> Int = 2    // emits myFn
fn my_fn () -> Int = 1   // emits myFn1 — warning`,
	},

	{
		Code:     "W0701",
		Severity: SeverityWarning,
		Title:    "channel of mutable element type",
		Phase:    PhaseLint,
		Spec:     "10",
		Explanation: `The channel's element type contains mutable values (Ref a,
Array a, Ptr T, Go.Slice a, Go.Map k v). Sharing mutable values
across goroutines is legal but race-prone, so the linter warns
(spec section 10). Prefer sending immutable Gom values, or make the
sharing explicit.`,
		Example: `let ch = Chan.make 0   // inferred as Chan (Ref Int)`,
	},
	{
		Code:     "W0702",
		Severity: SeverityWarning,
		Title:    "go expression captures a mutable variable",
		Phase:    PhaseLint,
		Spec:     "10",
		Explanation: `The "go { ... }" block captures a variable whose type contains
mutable values (Ref a, Array a, Ptr T, Go.Slice a, Go.Map k v), so
the goroutine can mutate state shared with its parent (spec section
10). Pass copies or immutable values instead.`,
		Example: `go { Ref.set counter 1 }   // counter: Ref Int is shared`,
	},

	{
		Code:     "W0801",
		Severity: SeverityWarning,
		Title:    "list accumulation shape is quadratic (cons-loop specialization does not apply)",
		Phase:    PhaseLint,
		Spec:     "3.1",
		Explanation: `The cons-recursion specialization compiles the leaf shape
[h, .., f args] into a buffer loop, but only for its narrow accepted
shape. The misses it leaves silent are still O(n^2): a second read of
the accumulated rest, accumulation through a call to another function
in the same recursion, List.append onto a recursive result, and
List.fold folders that append onto their accumulator each step. On
the slice List representation each of those copies the whole
accumulator per iteration. Rewrite the accumulation with Array.make +
Array.set and finish with Array.to_list, or collect conses and pay
one List.concat at the end.`,
		Example: `fn collect xs = List.fold (fn acc x -> List.append ~prefix: acc ~suffix: [x]) ~acc: [] xs
// W0801 — fold-internal concat copies acc every step`,
	},
	{
		Code:     "W0901",
		Severity: SeverityWarning,
		Title:    "a function value is discarded",
		Phase:    PhaseLint,
		Spec:     "4.1",
		Explanation: "A function value — including a partial application that still\n" +
			"has parameters left — is thrown away via `ignore e`, a wildcard\n" +
			"left-hand side (`let _ = e`), or a `_` inside a match arm pattern.\n" +
			"Partial applications discarded this way are silently lost, which\n" +
			"usually means the call was meant to be fully applied or bound to a\n" +
			"name. Bind the value to a name, apply the remaining arguments, or\n" +
			"write `//gom:allow W0901` when the discard is deliberate.",
		Example: `ignore (List.map f)   // f is never applied — the function is dropped`,
	},
}

// CodeTable returns the error-code table sorted by code. Use
// LookupCode for a single entry.
func CodeTable() []CodeInfo {
	return slices.Clone(codeTable)
}

// LookupCode returns the table entry for c, or false when the code is
// not registered.
func LookupCode(c Code) (CodeInfo, bool) {
	for _, info := range codeTable {
		if info.Code == c {
			return info, true
		}
	}
	return CodeInfo{}, false
}

// ValidateCodeTable checks the registry's invariants: well-formed,
// unique, sorted codes; letter-to-severity agreement; a declared
// category and phase; a single-line Title and a non-empty Explanation
// on every entry; and a well-formed Spec section reference when given.
// It reports the first violation found.
func ValidateCodeTable() error {
	cats := categoryNumbers()
	for i, info := range codeTable {
		code := string(info.Code)
		if !WellFormed(info.Code) {
			return fmt.Errorf("diag: code table entry %d: malformed code %q", i, code)
		}
		if i > 0 && codeTable[i-1].Code >= info.Code {
			return fmt.Errorf("diag: code table not sorted or duplicate code %q", code)
		}
		if want := expectedSeverity(info.Code); info.Severity != want {
			return fmt.Errorf("diag: %s: severity %v does not match letter %q",
				code, info.Severity, code[0])
		}
		if !cats[code[1:3]] {
			return fmt.Errorf("diag: %s: unknown category %q", code, code[1:3])
		}
		if info.Title == "" {
			return fmt.Errorf("diag: %s: empty title", code)
		}
		if strings.ContainsAny(info.Title, "\r\n") {
			return fmt.Errorf("diag: %s: title must be a single line", code)
		}
		if strings.TrimSpace(info.Explanation) == "" {
			return fmt.Errorf("diag: %s: empty explanation", code)
		}
		if !validPhase(info.Phase) {
			return fmt.Errorf("diag: %s: unknown phase %q", code, info.Phase)
		}
		if info.Spec != "" && !specRE.MatchString(info.Spec) {
			return fmt.Errorf("diag: %s: malformed spec reference %q", code, info.Spec)
		}
	}
	return nil
}
