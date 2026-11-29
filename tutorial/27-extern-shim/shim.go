package main

// hashString backs `fn hash_string` in main.gom. `package main` has no
// exported API, so the emitted Go name is lowercase; in a library package,
// exported .gomi members use their exported Go names instead. Signature
// drift is caught by the Go compiler when this package is built.
func hashString(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}
