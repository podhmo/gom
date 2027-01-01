package goiface

// UseFD is a portable fd-consuming fixture: raw terminal APIs such as
// x/term take the same small integer shape, but are not test dependencies.
func UseFD(fd int) int { return fd }
