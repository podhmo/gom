package abstractrolepkg

// Mirrors what a Gom implementation emits for the abstract receiver
// and role-method declaration in abstractrolepkg.gomi, so generated
// callers in the spec and fuzz harnesses can typecheck against the
// physical Go API.
type Shooter string

func MakeShooter(tag string) Shooter { return Shooter(tag) }

func Fire(s Shooter, n int64) int64 { return s.Fire(n) }

func (s Shooter) Fire(n int64) int64 { return n }
