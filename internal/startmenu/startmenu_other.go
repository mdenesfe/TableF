//go:build !windows

package startmenu

// Ensure is a no-op: only the Windows build has to list itself.
func Ensure(string) error { return nil }
