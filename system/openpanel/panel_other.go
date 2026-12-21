//go:build !darwin || !cgo

package openpanel

// An application asks Available before it decides which chooser to raise. Here
// the caller raises its own chooser; nothing is a failure, and no error is
// reported.
func Available() bool { return false }

// It is here so that a caller compiles and links everywhere; Available is what
// the caller branches on.
func ChooseDirectory(view uintptr, dir string) (path string, ok bool) {
	return "", false
}
