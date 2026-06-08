package wizardprogressbar

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ---------------------------------------------------------------------------
// Geometry defaults
// ---------------------------------------------------------------------------

const (
	defaultDotDiameter   float32 = 24
	defaultLineThickness float32 = 4
	defaultTextSize      float32 = 12
	defaultPadding       float32 = 8
	defaultTopPadding    float32 = 12
)

// ---------------------------------------------------------------------------
// Bar
// ---------------------------------------------------------------------------

// Bar is the wizard progress tracker widget. It renders an equally-distributed
// horizontal sequence of labelled step nodes connected by lines, all drawn
// with native Fyne canvas primitives.
//
// The widget integrates with the active Fyne theme by default. Supply explicit
// colour overrides and set UseThemeColors to false to take manual control.
type Bar struct {
	widget.BaseWidget

	// Steps is the ordered list of wizard steps.
	Steps []Step

	// DotDiameter is the diameter of each circular node in logical pixels.
	DotDiameter float32

	// LineThickness is the height of each connector rectangle in logical pixels.
	LineThickness float32

	// TextSize is the font size of step labels in logical pixels.
	TextSize float32

	// Padding is the extra horizontal space inside each step column.
	Padding float32

	// TopPadding is the space above the dot row.
	TopPadding float32

	// UseThemeColors controls colour sourcing. When true (the default) all
	// colour fields below are ignored and theme colours are used instead.
	UseThemeColors bool

	// ActiveColor overrides the visited/current dot and connector colour.
	ActiveColor color.Color

	// InactiveColor overrides the unvisited dot and connector colour.
	InactiveColor color.Color

	// DisabledColor overrides the disabled dot and label colour.
	DisabledColor color.Color

	// TextColor overrides the visited step label colour.
	TextColor color.Color
}

// New creates a Bar with the given steps, dot diameter, and line thickness.
//
// Pass 0 for dotDiameter or lineThickness to use the built-in defaults
// (24 and 4 respectively). The first non-disabled step is promoted to
// StepCurrent automatically when no step already carries an active state.
func New(steps []Step, dotDiameter, lineThickness float32) *Bar {
	if dotDiameter <= 0 {
		dotDiameter = defaultDotDiameter
	}
	if lineThickness <= 0 {
		lineThickness = defaultLineThickness
	}
	b := &Bar{
		Steps:          copySteps(steps),
		DotDiameter:    dotDiameter,
		LineThickness:  lineThickness,
		TextSize:       defaultTextSize,
		Padding:        defaultPadding,
		TopPadding:     defaultTopPadding,
		UseThemeColors: true,
	}
	autoPromote(b.Steps)
	b.ExtendBaseWidget(b)
	return b
}

// ---------------------------------------------------------------------------
// Public API
// ---------------------------------------------------------------------------

// SetSteps replaces the full step list and refreshes the widget. The
// auto-promote rule applies: if no step is Current or Visited the first
// non-disabled step is promoted to StepCurrent.
func (b *Bar) SetSteps(steps []Step) {
	b.Steps = copySteps(steps)
	autoPromote(b.Steps)
	b.Refresh()
}

// DisableStep marks the step at index as StepDisabled and refreshes.
// If the disabled step was StepCurrent, the nearest non-disabled neighbour
// (previous preferred, then next) becomes the new StepCurrent.
func (b *Bar) DisableStep(index int) {
	if !b.validIndex(index) {
		return
	}
	wasCurrent := b.Steps[index].State == StepCurrent
	b.Steps[index].State = StepDisabled
	if wasCurrent {
		b.rehomeCurrent(index)
	}
	b.Refresh()
}

// EnableStep restores a StepDisabled step to StepUnvisited and refreshes.
// This method is a no-op when the step is not disabled.
func (b *Bar) EnableStep(index int) {
	if !b.validIndex(index) || b.Steps[index].State != StepDisabled {
		return
	}
	b.Steps[index].State = StepUnvisited
	b.Refresh()
}

// ToggleStep disables an enabled step or enables a disabled one.
func (b *Bar) ToggleStep(index int) {
	if !b.validIndex(index) {
		return
	}
	if b.Steps[index].State == StepDisabled {
		b.Steps[index].State = StepUnvisited
	} else {
		wasCurrent := b.Steps[index].State == StepCurrent
		b.Steps[index].State = StepDisabled
		if wasCurrent {
			b.rehomeCurrent(index)
		}
	}
	b.Refresh()
}

// ---------------------------------------------------------------------------
// fyne.Widget interface
// ---------------------------------------------------------------------------

// MinSize returns the smallest size at which the widget remains legible.
func (b *Bar) MinSize() fyne.Size {
	n := float32(max(len(b.Steps), 1))
	minW := n * (b.DotDiameter + b.Padding*2)
	minH := b.TopPadding + b.DotDiameter + theme.InnerPadding() + b.TextSize + theme.InnerPadding()
	return fyne.NewSize(minW, minH)
}

// CreateRenderer satisfies fyne.Widget and returns the custom renderer.
func (b *Bar) CreateRenderer() fyne.WidgetRenderer {
	r := newBarRenderer(b)
	r.Refresh()
	return r
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// validIndex reports whether index is within the Steps slice.
func (b *Bar) validIndex(index int) bool {
	return index >= 0 && index < len(b.Steps)
}

// rehomeCurrent finds the nearest non-disabled neighbour of fromIndex and
// promotes it to StepCurrent, searching backwards first then forwards.
func (b *Bar) rehomeCurrent(fromIndex int) {
	for i := fromIndex - 1; i >= 0; i-- {
		if b.Steps[i].State != StepDisabled {
			b.Steps[i].State = StepCurrent
			return
		}
	}
	for i := fromIndex + 1; i < len(b.Steps); i++ {
		if b.Steps[i].State != StepDisabled {
			b.Steps[i].State = StepCurrent
			return
		}
	}
}

// copySteps returns a shallow copy of steps so the caller's slice is not
// mutated by the widget.
func copySteps(steps []Step) []Step {
	out := make([]Step, len(steps))
	copy(out, steps)
	return out
}

// autoPromote sets the first non-disabled step to StepCurrent when no step
// is already StepCurrent or StepVisited. Safe to call on an empty slice.
//
// Two passes are required: the first confirms no active state exists anywhere
// in the slice before the second promotes the first eligible step. A single
// combined pass would incorrectly promote an early Unvisited step without
// seeing a StepCurrent or StepVisited that appears later in the slice.
func autoPromote(steps []Step) {
	for _, s := range steps {
		if s.State == StepCurrent || s.State == StepVisited {
			return
		}
	}
	for i, s := range steps {
		if s.State != StepDisabled {
			steps[i].State = StepCurrent
			return
		}
	}
}
