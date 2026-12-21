package tokens

import (
	"math"
	"time"
)

// The same as CSS cubic-bezier(P1.X, P1.Y, P2.X, P2.Y).
type Bezier struct {
	P1, P2 [2]float32
}

// The three values are only meaningful together: use a preset from
// [MotionScale] or set all three, never one.
type Spring struct {
	Mass, Stiffness, Damping float32
}

func CriticalDamping(stiffness, mass float32) float32 {
	return 2 * float32(math.Sqrt(float64(stiffness)*float64(mass)))
}

// The values map the published web motion tokens v0.192 to a desktop pace.
// Each duration stop is one published role. The ceiling is long2, because the
// extra-long roles are full-screen choreography that a desktop window never
// needs. 500 ms is also the tooltip delay and the 30-frame (500 ms at 60 Hz)
// motion default.

type MotionScale struct {
	// Strictly increasing, each one published duration role.
	//
	// DurXFast is for state layers and hover feedback, DurFast for small
	// component transitions, DurNormal for a standard enter or transition,
	// DurSlow for emphasized or large transitions and fades, and DurXSlow
	// for the slowest motion and delays. DurXFast takes short1 because
	// pointer feedback must feel instant.
	DurXFast  time.Duration // short1, 50 ms
	DurFast   time.Duration // short3, 150 ms
	DurNormal time.Duration // medium1, 250 ms
	DurSlow   time.Duration // medium4, 400 ms
	DurXSlow  time.Duration // long2, 500 ms

	// Accelerate is for exits, Decelerate for enters.
	EaseStandard           Bezier
	EaseStandardAccelerate Bezier
	EaseStandardDecelerate Bezier

	// EaseEmphasized is the source's single-bezier stand-in for its
	// two-segment path, which one cubic-bezier cannot represent. The
	// accelerate and decelerate pair is exact.
	EaseEmphasized           Bezier
	EaseEmphasizedAccelerate Bezier
	EaseEmphasizedDecelerate Bezier

	SpringDefault Spring // critically damped, brisk: enter/exit scale
	SpringSnappy  Spring // slightly underdamped: button-press "pop"
	SpringGentle  Spring // critically damped, soft: large soft reveals
}

// A frame count of zero is commonly read as "use the default", so a caller
// that snaps must skip the animation primitive on a zero duration.
//
// The spring presets are not retuned: no finite spring completes in one frame,
// and a stiffness that fakes it diverges in an explicit integrator at 60 Hz. A
// spring-driven component reads the zero durations and jumps to its target.
//
// The theme's Motion field emits it while the OS Reduce Motion preference is
// on.
func (m MotionScale) Reduced() MotionScale {
	m.DurXFast = 0
	m.DurFast = 0
	m.DurNormal = 0
	m.DurSlow = 0
	m.DurXSlow = 0
	return m
}

// Treat it as read-only: a change to a package-level value changes it for
// every consumer in the process. Copy and edit a value instead.
var Motion = MotionScale{
	DurXFast:  50 * time.Millisecond,
	DurFast:   150 * time.Millisecond,
	DurNormal: 250 * time.Millisecond,
	DurSlow:   400 * time.Millisecond,
	DurXSlow:  500 * time.Millisecond,

	EaseStandard:           Bezier{P1: [2]float32{0.2, 0}, P2: [2]float32{0, 1}},
	EaseStandardAccelerate: Bezier{P1: [2]float32{0.3, 0}, P2: [2]float32{1, 1}},
	EaseStandardDecelerate: Bezier{P1: [2]float32{0, 0}, P2: [2]float32{0, 1}},

	EaseEmphasized:           Bezier{P1: [2]float32{0.2, 0}, P2: [2]float32{0, 1}},
	EaseEmphasizedAccelerate: Bezier{P1: [2]float32{0.3, 0}, P2: [2]float32{0.8, 0.15}},
	EaseEmphasizedDecelerate: Bezier{P1: [2]float32{0.05, 0.7}, P2: [2]float32{0.1, 1}},

	SpringDefault: Spring{Mass: 1, Stiffness: 80, Damping: criticalDamping80},
	SpringSnappy:  Spring{Mass: 1, Stiffness: 300, Damping: 22},
	SpringGentle:  Spring{Mass: 1, Stiffness: 20, Damping: criticalDamping20},
}

// Variables because math.Sqrt is not a constant expression.
var (
	criticalDamping80 = CriticalDamping(80, 1)
	criticalDamping20 = CriticalDamping(20, 1)
)
