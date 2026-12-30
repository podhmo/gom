package lowermethodpkg

// Mirrors what a Gom implementation emits for the declarations in
// lowermethodpkg.gomi, so generated callers in the spec and fuzz
// harnesses can typecheck against the physical Go API.
type Greeter string

func Seal(g Greeter, _ struct{}) struct{} { return struct{}{} }

func (g Greeter) sealed() { Seal(g, struct{}{}) }

func String(g Greeter, _ struct{}) string { return string(g) }

func (g Greeter) String() string { return String(g, struct{}{}) }
