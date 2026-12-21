package tokens

// Values are in dp; the names follow the Tailwind border-radius names.
type RadiusScale struct {
	None float32
	Sm   float32
	Base float32
	Md   float32
	Lg   float32
	Xl   float32
	Xl2  float32
	Xl3  float32
	Full float32 // pill / full-circle
}

// Treat it as read-only: a change to a package-level value changes it for
// every consumer in the process. Copy and edit a value instead.
var Radius = RadiusScale{
	None: 0,
	Sm:   2,
	Base: 4,
	Md:   6,
	Lg:   8,
	Xl:   12,
	Xl2:  16,
	Xl3:  24,
	Full: 9999,
}
