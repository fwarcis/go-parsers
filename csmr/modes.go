package csmr

// Mode configures [Consumer] matching behavior.
type Mode uint64

const (
	// DefaultMode enables failure propagation and value addition.
	DefaultMode = Mode(0)

	// CheckMode matches values without failing the [Consumer],
	// adding them to the [Target], or advancing the [Source].
	CheckMode = ModeNotFail | ModeNotAdd | ModeUnscan

	// IgnoreMode matches and advances the [Source] without failing the
	// [Consumer]
	// or adding values to the [Target].
	IgnoreMode = ModeNotFail | ModeNotAdd
)

const (
	// ModeNotFail prevents a failed match from failing the [Consumer].
	ModeNotFail Mode = 1 << iota

	// ModeNotAdd prevents matched values from being added to the [Target].
	ModeNotAdd

	// ModeUnscan restores the [Source] state after [Consumer] matching methods.
	ModeUnscan
)
