package export

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/vibrantgio/theme/theme"
	"github.com/vibrantgio/theme/tokens"
)

type Snapshot struct {
	// The accent is the only row a machine's own settings move, so the dark
	// set is the recorded dark set carrying the emitted set's accent.
	PlatformLight, PlatformDark tokens.PlatformColors

	Typography tokens.Typography
	Density    tokens.Density
	Motion     tokens.MotionScale
	Spacing    tokens.SpacingScale
	Radius     tokens.RadiusScale
}

// Type is not consumed: it duplicates Typography's sizes. The colour emission
// is the platform's set for the light appearance; its dark counterpart is the
// recorded dark set carrying the emitted accent. The density emission must be
// tokens.Comfortable or tokens.Compact, because theme.json records density as
// a named setting plus both settings' metrics, not as free-form numbers.
func Capture(th theme.Theme) (Snapshot, error) {
	var s Snapshot
	if th.Platform == nil || th.Typography == nil || th.Density == nil || th.Motion == nil || th.Spacing == nil || th.Radius == nil {
		return s, fmt.Errorf("export: Capture: theme has nil observables; every consumed field of theme.Theme must be set")
	}
	var err error
	if s.PlatformLight, err = th.Platform.First(); err != nil {
		return s, fmt.Errorf("export: Capture: Platform: %w", err)
	}
	s.PlatformDark = tokens.PlatformDark.WithAccent(s.PlatformLight.ControlAccent)
	if s.Typography, err = th.Typography.First(); err != nil {
		return s, fmt.Errorf("export: Capture: Typography: %w", err)
	}
	if s.Density, err = th.Density.First(); err != nil {
		return s, fmt.Errorf("export: Capture: Density: %w", err)
	}
	if s.Motion, err = th.Motion.First(); err != nil {
		return s, fmt.Errorf("export: Capture: Motion: %w", err)
	}
	if s.Spacing, err = th.Spacing.First(); err != nil {
		return s, fmt.Errorf("export: Capture: Spacing: %w", err)
	}
	if s.Radius, err = th.Radius.First(); err != nil {
		return s, fmt.Errorf("export: Capture: Radius: %w", err)
	}

	if _, ok := densitySetting(s.Density); !ok {
		return s, fmt.Errorf("export: Capture: the density emission is neither tokens.Comfortable nor tokens.Compact; theme.json records density as a named setting, so only the published settings are reproducible")
	}
	return s, nil
}

func densitySetting(d tokens.Density) (string, bool) {
	switch d {
	case tokens.Comfortable:
		return "comfortable", true
	case tokens.Compact:
		return "compact", true
	}
	return "", false
}

// Existing files are overwritten: the tree is generated output, regenerated
// whole.
func Write(dir string, s Snapshot) error {
	if err := os.MkdirAll(filepath.Join(dir, "foundations"), 0o755); err != nil {
		return fmt.Errorf("export: Write: %w", err)
	}
	js, err := themeJSON(s)
	if err != nil {
		return fmt.Errorf("export: Write: %w", err)
	}
	files := []struct {
		name    string
		content []byte
	}{
		{"theme.json", js},
		{"styles.css", []byte(stylesCSS(s))},
		{"readme.md", []byte(readmeMD(s))},
		{filepath.Join("foundations", "color.html"), []byte(colorHTML(s))},
		{filepath.Join("foundations", "type.html"), []byte(typeHTML(s))},
		{filepath.Join("foundations", "layout.html"), []byte(layoutHTML(s))},
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f.name), f.content, 0o644); err != nil {
			return fmt.Errorf("export: Write: %w", err)
		}
	}
	return nil
}
