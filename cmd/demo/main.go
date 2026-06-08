// Command demo demonstrates the WizardProgressBar widget.
//
// Run from the repository root:
//
//	go run ./cmd/demo
package main

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	wpb "github.com/yourorg/wizardprogressbar"
)

// ---------------------------------------------------------------------------
// Step data
// ---------------------------------------------------------------------------

// demoSteps returns a 9-step list. Indices toggleA (2) and toggleB (6) are
// the toggleable steps, giving clear bar segments before, between, and after
// any gaps.
//
//	0:Login  1:Profile  2:Address  3:Payment  4:Review  5:Confirm  6:Sign-off  7:Dispatch  8:Finish
func demoSteps() []wpb.Step {
	return []wpb.Step{
		{Label: "Login"},
		{Label: "Profile"},
		{Label: "Address"},
		{Label: "Payment"},
		{Label: "Review"},
		{Label: "Confirm"},
		{Label: "Sign-off"},
		{Label: "Dispatch"},
		{Label: "Finish"},
	}
}

const toggleA = 2 // "Address"
const toggleB = 6 // "Sign-off"

// ---------------------------------------------------------------------------
// Colour schemes
// ---------------------------------------------------------------------------

// scheme holds a named set of colour overrides for the Bar widget.
type scheme struct {
	name     string
	active   color.Color
	inactive color.Color
	disabled color.Color
	text     color.Color
}

// rgba is a convenience constructor for opaque RGBA colours.
func rgba(r, g, b uint8) color.Color {
	return color.RGBA{R: r, G: g, B: b, A: 0xFF}
}

// schemes is the list of preset colour options shown in the demo.
var schemes = []scheme{
	{
		name:     "Ocean",
		active:   rgba(0x00, 0x7A, 0xFF),
		inactive: rgba(0xB0, 0xC8, 0xE8),
		disabled: rgba(0xCC, 0xCC, 0xCC),
		text:     rgba(0x22, 0x22, 0x22),
	},
	{
		name:     "Forest",
		active:   rgba(0x2E, 0x7D, 0x32),
		inactive: rgba(0xA5, 0xC8, 0xA7),
		disabled: rgba(0xCC, 0xCC, 0xCC),
		text:     rgba(0x1B, 0x5E, 0x20),
	},
	{
		name:     "Sunset",
		active:   rgba(0xFF, 0x57, 0x22),
		inactive: rgba(0xFF, 0xCC, 0xBC),
		disabled: rgba(0xCC, 0xCC, 0xCC),
		text:     rgba(0xBF, 0x36, 0x0C),
	},
	{
		name:     "Plum",
		active:   rgba(0x6A, 0x1B, 0x9A),
		inactive: rgba(0xCE, 0x93, 0xD8),
		disabled: rgba(0xCC, 0xCC, 0xCC),
		text:     rgba(0x4A, 0x14, 0x8C),
	},
	{
		name:     "Slate",
		active:   rgba(0x37, 0x47, 0x4F),
		inactive: rgba(0xB0, 0xBE, 0xC5),
		disabled: rgba(0xCC, 0xCC, 0xCC),
		text:     rgba(0x26, 0x32, 0x38),
	},
	{
		name:     "Rose",
		active:   rgba(0xE9, 0x1E, 0x63),
		inactive: rgba(0xF4, 0x8F, 0xB1),
		disabled: rgba(0xCC, 0xCC, 0xCC),
		text:     rgba(0x88, 0x00, 0x37),
	},
}

// applyScheme applies s to all bars in the slice.
func applyScheme(s scheme, bars []*wpb.Bar) {
	for _, b := range bars {
		b.UseThemeColors = false
		b.ActiveColor = s.active
		b.InactiveColor = s.inactive
		b.DisabledColor = s.disabled
		b.TextColor = s.text
		b.Refresh()
	}
}

// applyTheme restores theme-driven colours on all bars.
func applyTheme(bars []*wpb.Bar) {
	for _, b := range bars {
		b.UseThemeColors = true
		b.ActiveColor = nil
		b.InactiveColor = nil
		b.DisabledColor = nil
		b.TextColor = nil
		b.Refresh()
	}
}

// ---------------------------------------------------------------------------
// Navigation helpers
// ---------------------------------------------------------------------------

// findCurrent returns the index of the StepCurrent step, or -1.
func findCurrent(steps []wpb.Step) int {
	for i := range steps {
		if steps[i].State == wpb.StepCurrent {
			return i
		}
	}
	return -1
}

// advanceAll moves all bars forward one step, skipping disabled steps.
func advanceAll(bars ...*wpb.Bar) {
	for _, b := range bars {
		idx := findCurrent(b.Steps)
		if idx < 0 {
			continue
		}
		next := -1
		for i := idx + 1; i < len(b.Steps); i++ {
			if b.Steps[i].State != wpb.StepDisabled {
				next = i
				break
			}
		}
		if next < 0 {
			continue
		}
		b.Steps[idx].State = wpb.StepVisited
		b.Steps[next].State = wpb.StepCurrent
		b.Refresh()
	}
}

// backAll moves all bars back one step, skipping disabled steps.
func backAll(bars ...*wpb.Bar) {
	for _, b := range bars {
		idx := findCurrent(b.Steps)
		if idx <= 0 {
			continue
		}
		prev := -1
		for i := idx - 1; i >= 0; i-- {
			if b.Steps[i].State != wpb.StepDisabled {
				prev = i
				break
			}
		}
		if prev < 0 {
			continue
		}
		b.Steps[idx].State = wpb.StepUnvisited
		b.Steps[prev].State = wpb.StepCurrent
		b.Refresh()
	}
}

// resetAll restores all bars to the initial state.
func resetAll(bars ...*wpb.Bar) {
	for _, b := range bars {
		b.SetSteps(demoSteps())
	}
}

// toggleLabel returns the appropriate button text for a toggleable step.
func toggleLabel(b *wpb.Bar, idx int) string {
	label := demoSteps()[idx].Label
	if b.Steps[idx].State == wpb.StepDisabled {
		return fmt.Sprintf("Enable \"%s\"", label)
	}
	return fmt.Sprintf("Disable \"%s\"", label)
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	a := app.New()
	w := a.NewWindow("Wizard Progress Bar – Demo")
	w.Resize(fyne.NewSize(980, 480))

	bar1 := wpb.New(demoSteps(), 0, 0)  // default  dot=24, line=4
	bar2 := wpb.New(demoSteps(), 4, 4)  // flat bar dot=4,  line=4
	bar3 := wpb.New(demoSteps(), 14, 2) // small    dot=14, line=2

	all := []*wpb.Bar{bar1, bar2, bar3}

	toggleBtnA := widget.NewButton("", nil)
	toggleBtnB := widget.NewButton("", nil)

	updateToggleLabels := func() {
		toggleBtnA.SetText(toggleLabel(bar1, toggleA))
		toggleBtnB.SetText(toggleLabel(bar1, toggleB))
	}
	updateToggleLabels()

	toggleBtnA.OnTapped = func() {
		for _, b := range all {
			b.ToggleStep(toggleA)
		}
		updateToggleLabels()
	}
	toggleBtnB.OnTapped = func() {
		for _, b := range all {
			b.ToggleStep(toggleB)
		}
		updateToggleLabels()
	}

	advanceBtn := widget.NewButton("Next →", func() { advanceAll(all...) })
	backBtn := widget.NewButton("← Back", func() { backAll(all...) })
	resetBtn := widget.NewButton("Reset", func() {
		resetAll(all...)
		updateToggleLabels()
	})

	// "Theme" restores Fyne theme colours; each named button applies a preset.
	schemeButtons := []fyne.CanvasObject{
		widget.NewButton("Theme", func() { applyTheme(all) }),
		widget.NewSeparator(),
	}
	for _, s := range schemes {
		s := s
		schemeButtons = append(schemeButtons, widget.NewButton(s.name, func() {
			applyScheme(s, all)
		}))
	}

	content := container.NewVBox(
		widget.NewLabel("Default (dot=24, line=4):"),
		bar1,
		widget.NewSeparator(),
		widget.NewLabel("Flat bar (dot=4, line=4):"),
		bar2,
		widget.NewSeparator(),
		widget.NewLabel("Small (dot=14, line=2):"),
		bar3,
		widget.NewSeparator(),
		container.NewHBox(
			backBtn, advanceBtn, resetBtn,
			widget.NewSeparator(),
			toggleBtnA, toggleBtnB,
		),
		widget.NewSeparator(),
		widget.NewLabel("Colour scheme:"),
		container.NewHBox(schemeButtons...),
	)

	w.SetContent(content)
	w.ShowAndRun()
}
