package wizardprogressbar

// ---------------------------------------------------------------------------
// StepState
// ---------------------------------------------------------------------------

// StepState describes the visual and navigational state of a single wizard step.
type StepState int

const (
	// StepUnvisited is the default state for a step that has not been reached.
	StepUnvisited StepState = iota

	// StepVisited marks a step that the user has completed.
	StepVisited

	// StepCurrent marks the step the user is presently on. At most one step
	// should carry this state at any time.
	StepCurrent

	// StepDisabled marks a step that cannot currently be reached. Connector
	// lines touching a disabled step are hidden, producing a visual gap.
	StepDisabled
)

// ---------------------------------------------------------------------------
// Step
// ---------------------------------------------------------------------------

// Step is the data record for a single position in the progress bar.
type Step struct {
	// Label is the text shown beneath the step's dot.
	Label string

	// State controls the visual appearance of the dot, label, and adjacent
	// connector lines.
	State StepState
}
