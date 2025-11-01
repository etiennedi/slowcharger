package domain

// State is a Snapshot of current system state at a tick.
type State struct {
	ActualSoC     float64 // battery's true state of charge, %
	CurrentMinSoC float64 // ESS currently enforced min SoC, %
}

// Decision is the result of a control decision.
type Decision struct {
	ShouldUpdate bool
	NewMinSoC    float64 // only valid if ShouldUpdate == true
	Reason       string  // human-readable log/debug
}
