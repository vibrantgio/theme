package tokens

// Each is a floor on |Lc|, color.Magnitude.
const (
	// APCA's published minimum for body text.
	TextFloor = 75.0

	// APCA's published minimum for a non-text graphic. A shape carries its
	// meaning in its outline as well as its value, so it is held lower
	// than text.
	GraphicFloor = 45.0
)
