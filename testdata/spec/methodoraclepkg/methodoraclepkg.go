package methodoraclepkg

// Mirrors what a Gom implementation emits for the one-field record and
// @method declaration in methodoraclepkg.gomi, so generated callers in
// the spec and fuzz harnesses can typecheck against the physical Go API.
type Shooter string

func Fire(s Shooter, n int64) int64 { return s.Fire(n) }

func (s Shooter) Fire(n int64) int64 { return n }
