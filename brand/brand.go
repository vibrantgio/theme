package brand

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/vibrantgio/theme/system"
	"github.com/vibrantgio/theme/tokens"
)

// The design system's name, not an application's: the file is shared by every
// application that adopts the brand. The path is per user and not per
// application, because a kept brand is applied to everything the person opens.
const dirName = "vibrantgio"

// The same name as theme/export's file on purpose: both files answer "which
// colour is this theme".
const fileName = "theme.json"

// One folder for the same reason the file is one file: a style dropped in once
// is available to everything that looks.
const stylesDirName = "styles"

// The zero Brand is "nothing kept": ThemeColor's alpha is zero, which no kept
// colour has.
type Brand struct {
	// Opaque. The platform's accent rows are rebuilt for it, and nothing else
	// derives from it.
	ThemeColor color.NRGBA

	// A name, not a set of colours: the styling is derived from it, and the
	// derivation may improve. Empty means nothing chosen, and the reader's
	// default applies; an unknown name means that reader's default too.
	Style StylePair

	// Empty is Roboto Mono, the default Code face. The one other name this
	// package applies is "JetBrains Mono"; any other string is stored as
	// written and ignored at apply time, the same fallback empty uses.
	Mono string

	// Provenance only: nothing reads it back as input. Empty means the chooser
	// had nothing to say.
	Source string

	// A state of its own and not an absent colour: a file that keeps nothing
	// is not the same answer as a person choosing the platform's colour.
	// ThemeColor is the zero colour while it is set.
	FollowSystem bool

	// [Save] fills it with the current time when it is zero.
	Saved time.Time
}

// The two are never derived from each other: a highlighter style is fitted to
// one surface, and a set balanced against a near-white page is not the set for
// a near-black one.
//
// Either member may be empty: nothing was chosen for that appearance, and the
// reader's own default stands in.
type StylePair struct {
	Light string
	Dark  string
}

// A file in the spelling that predates the pair names one style with no
// appearance, and it arrives here in both members. The reader sorts it out by
// measuring the style, which this package cannot do.
func (p StylePair) Names() (light, dark string) { return p.Light, p.Dark }

func (p StylePair) Chosen() bool { return p.Light != "" || p.Dark != "" }

func (b Brand) Chosen() bool { return b.ThemeColor.A != 0 }

// WithEmoji applies also when Mono is empty or unknown. A caller that
// snapshots DefaultTypography while the stream is about to emit this value
// flashes tofu on the first emoji and Roboto Mono on the first code block.
func (b Brand) Typography() tokens.Typography {
	return tokens.CodeFace(b.Mono).WithEmoji()
}

// Nil when nothing was kept, so splatting the result into a stream constructor
// changes nothing. The theme-colour option pins the accent: a chosen brand
// outranks the desktop's accent, and light and dark still follow the OS. A
// brand that follows the system contributes no theme-colour option, so the
// stream keeps following the platform's colour. The [system.WithTypography]
// option always comes along, so the stream applies the same value
// [Brand.Typography] snapshots.
func (b Brand) Options() []system.Option {
	if !b.Chosen() && !b.FollowSystem {
		return nil
	}
	opts := make([]system.Option, 0, 2)
	if !b.FollowSystem {
		opts = append(opts, system.WithThemeColor(b.ThemeColor))
	}
	return append(opts, system.WithTypography(tokens.CodeFace(b.Mono).WithEmoji()))
}

// It creates nothing.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("brand: path: %w", err)
	}
	return filepath.Join(dir, dirName, fileName), nil
}

// It creates nothing and does not report whether the folder is there: a folder
// nobody has made yet holds no styles, the same answer as an empty one.
func StylesDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("brand: styles dir: %w", err)
	}
	return filepath.Join(dir, dirName, stylesDirName), nil
}

// The zero [Brand] for every failure: no file, an unreadable directory, a file
// that is not JSON, a theme colour that is not a colour. Nothing an
// application does with a brand is worth failing to start over. Use [Load]
// when the difference between "no file" and "a file that would not parse"
// matters; neither is worth interrupting a person over.
func Kept() Brand {
	b, _, err := Load()
	if err != nil {
		return Brand{}
	}
	return b
}

func KeptFrom(path string) Brand {
	b, _, err := LoadFrom(path)
	if err != nil {
		return Brand{}
	}
	return b
}

// The bool reports whether a brand was found; the error reports why one could
// not be read. A missing file is (zero, false, nil): not having chosen a brand
// is not a failure.
func Load() (Brand, bool, error) {
	path, err := Path()
	if err != nil {
		return Brand{}, false, err
	}
	return LoadFrom(path)
}

func LoadFrom(path string) (Brand, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Brand{}, false, nil
	}
	if err != nil {
		return Brand{}, false, fmt.Errorf("brand: load: %w", err)
	}
	var f file
	if err := json.Unmarshal(data, &f); err != nil {
		return Brand{}, false, fmt.Errorf("brand: load %s: %w", path, err)
	}
	b := Brand{Style: f.Style.pair(), Mono: strings.TrimSpace(f.Mono), Source: f.Source, FollowSystem: f.FollowSystem}
	if !f.FollowSystem {
		// A file that follows the system carries no colour, so there is none
		// to check.
		hex := f.ThemeColor
		if hex == "" {
			hex = f.Seed
		}
		c, err := parseHex(hex)
		if err != nil {
			return Brand{}, false, fmt.Errorf("brand: load %s: %w", path, err)
		}
		b.ThemeColor = c
	}
	if f.Saved != "" {
		// An unreadable timestamp costs the provenance, not the brand: the
		// colour is what the file is for, and it parsed.
		if ts, err := time.Parse(time.RFC3339, f.Saved); err == nil {
			b.Saved = ts
		}
	}
	return b, true, nil
}

// A brand that neither carries a colour nor follows the system is refused:
// [Kept] would read the file back as nothing kept.
func Save(b Brand) error {
	path, err := Path()
	if err != nil {
		return err
	}
	return SaveTo(path, b)
}

func SaveTo(path string, b Brand) error {
	if !b.Chosen() && !b.FollowSystem {
		return errors.New("brand: save: the brand carries no colour")
	}
	if b.Saved.IsZero() {
		b.Saved = time.Now()
	}
	// A brand that follows the system writes no colour: the file says which
	// colour was kept, and no colour was.
	hex := hexRGB(b.ThemeColor)
	if b.FollowSystem {
		hex = ""
	}
	data, err := json.MarshalIndent(file{
		ThemeColor:   hex,
		Style:        styleFrom(b.Style),
		Mono:         strings.TrimSpace(b.Mono),
		Source:       b.Source,
		FollowSystem: b.FollowSystem,
		Saved:        b.Saved.UTC().Format(time.RFC3339),
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("brand: save: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("brand: save: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("brand: save: %w", err)
	}
	return nil
}

// Separate from [Brand], so the file's spelling is decided once here. The key
// "themeColour" and the lowercase #rrggbb spelling are theme/export's, so an
// exported theme.json loads as this file without translation. "mono" sits
// beside "themeColour" and not under a "fonts" object for the same reason:
// unknown keys are ignored.
type file struct {
	ThemeColor string `json:"themeColour,omitempty"`
	// Seed is the retired key the colour was written under before it took its own
	// name. Read for one release, never written.
	Seed   string      `json:"seed,omitempty"`
	Style  *styleField `json:"style,omitempty"`
	Mono   string      `json:"mono,omitempty"`
	Source string      `json:"source,omitempty"`
	// Absent from every file that pins a colour, so a file written before the
	// flag reads as one that pins. A key of its own and not a word in
	// "source": "source" is free text that a chooser fills in.
	FollowSystem bool   `json:"followSystem,omitempty"`
	Saved        string `json:"saved,omitempty"`
}

// A plain string is the spelling from before a theme carried a pair, naming
// one style with no appearance: it is read and never written. JSON tells the
// two spellings apart, not a version number.
type styleField struct {
	Light string `json:"light,omitempty"`
	Dark  string `json:"dark,omitempty"`
}

// An unchosen style leaves no key behind, so the file says what was chosen and
// nothing else.
func styleFrom(p StylePair) *styleField {
	f := styleField{Light: strings.TrimSpace(p.Light), Dark: strings.TrimSpace(p.Dark)}
	if f.Light == "" && f.Dark == "" {
		return nil
	}
	return &f
}

// A missing field is the empty pair: nothing chosen.
func (f *styleField) pair() StylePair {
	if f == nil {
		return StylePair{}
	}
	return StylePair{Light: f.Light, Dark: f.Dark}
}

// A bare string fills both members with the one name the file has. It is not a
// claim about which appearance the style was fitted to: nothing here can
// measure that.
func (f *styleField) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		one = strings.TrimSpace(one)
		*f = styleField{Light: one, Dark: one}
		return nil
	}
	// A named type without the method, so unmarshalling it does not call this
	// one again.
	type object styleField
	var o object
	if err := json.Unmarshal(data, &o); err != nil {
		return fmt.Errorf("style is neither a name nor a light/dark pair: %w", err)
	}
	*f = styleField{Light: strings.TrimSpace(o.Light), Dark: strings.TrimSpace(o.Dark)}
	return nil
}

// A kept colour is opaque, so alpha is never written.
func hexRGB(c color.NRGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// Anything else is an error: a file whose colour cannot be read has no brand
// in it, and saying so is more useful than guessing a colour.
func parseHex(s string) (color.NRGBA, error) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(h) != 6 {
		return color.NRGBA{}, fmt.Errorf("theme colour %q is not a #rrggbb colour", s)
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("theme colour %q is not a #rrggbb colour", s)
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}, nil
}
