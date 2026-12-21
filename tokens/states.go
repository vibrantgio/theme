package tokens

// What each state paints is the platform's answer, which the component reads
// off [PlatformColors].
type State int

const (
	StateNormal State = iota
	StateHover
	StatePressed
	StateSelected
	StateDisabled
	StateFocus
	StateDragged
)
