package abstractsum

// Mirrors the generated representation of an implementation-side sum
// type exported abstractly through the .gomi above.
type Hidden interface{ isHidden() }

type hiddenSome struct{}

func (hiddenSome) isHidden() {}
