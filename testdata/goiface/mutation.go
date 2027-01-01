package goiface

// Counter is the pointer-receiver mutation fixture: Inc mutates its
// receiver for no other result, IncResult returns a value derived
// from the mutation, and Value is the value-receiver control.
type Counter struct{ N int64 }

// NewCounter returns a Counter by value.
func NewCounter() Counter { return Counter{} }

// Inc increments the receiver.
func (c *Counter) Inc() { c.N++ }

// IncResult increments the receiver and observes the mutation.
func (c *Counter) IncResult() int64 { c.N++; return c.N }

// Value reads the receiver without mutating it.
func (c Counter) Value() int64 { return c.N }

// CounterBox nests Counter for temporary field-chain cases.
type CounterBox struct{ C Counter }

// NewCounterBox returns a CounterBox by value.
func NewCounterBox() CounterBox { return CounterBox{} }

// SharedCounter is the package-variable control: mutation through it
// remains observable after the call.
var SharedCounter Counter
