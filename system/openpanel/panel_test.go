package openpanel

import (
	"runtime"
	"testing"
)

// The panel itself is not driven here: presenting it would need a window and a
// reader to answer it.
func TestOnlyMacOSOffersAPanel(t *testing.T) {
	want := runtime.GOOS == "darwin" && builtWithCgo
	if got := Available(); got != want {
		t.Errorf("Available() = %v on %s, want %v", got, runtime.GOOS, want)
	}
}

// The stub must answer nothing rather than an empty path that reads as a choice.
func TestWithNoPanelNothingIsChosen(t *testing.T) {
	if Available() {
		t.Skip("this platform has a panel of its own")
	}
	if path, ok := ChooseDirectory(0, "/vaults/Second Brain"); ok || path != "" {
		t.Errorf("ChooseDirectory answered %q, %v; want nothing chosen", path, ok)
	}
}
