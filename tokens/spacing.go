package tokens

// Values are in dp on the 4-pt grid; field names match the Tailwind spacing
// key.
type SpacingScale struct {
	S0  float32
	S1  float32
	S2  float32
	S3  float32
	S4  float32
	S5  float32
	S6  float32
	S8  float32
	S10 float32
	S12 float32
	S16 float32
	S20 float32
	S24 float32
}

// Treat it as read-only: a change to a package-level value changes it for
// every consumer in the process. Copy and edit a value instead.
var Spacing = SpacingScale{
	S0:  0,
	S1:  4,
	S2:  8,
	S3:  12,
	S4:  16,
	S5:  20,
	S6:  24,
	S8:  32,
	S10: 40,
	S12: 48,
	S16: 64,
	S20: 80,
	S24: 96,
}
