// Package wizardprogressbar provides a horizontal step-based wizard progress
// tracker as a native Fyne v2 widget.
//
// The widget renders an equally-distributed sequence of labelled steps
// connected by lines. Each step carries one of four states (Unvisited,
// Visited, Current, Disabled) which drive dot colour, label colour, and
// connector-line visibility. Disabled steps create a visual gap in the bar;
// the segments on either side are unaffected and render independently.
//
// Quick start:
//
//	bar := wizardprogressbar.New([]wizardprogressbar.Step{
//	    {Label: "Login"},
//	    {Label: "Details"},
//	    {Label: "Confirm"},
//	    {Label: "Finish"},
//	}, 0, 0)
//
// Pass 0 for dotDiameter or lineThickness to accept the built-in defaults.
// The first non-disabled step is promoted to StepCurrent automatically when
// no step carries an explicit active state.
package wizardprogressbar
