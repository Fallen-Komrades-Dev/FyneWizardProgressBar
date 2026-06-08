package wizardprogressbar

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

// ---------------------------------------------------------------------------
// barRenderer
// ---------------------------------------------------------------------------

// barRenderer is the fyne.WidgetRenderer for Bar. It owns three persistent
// slices of canvas objects — one per step for lines, dots, and labels — and
// updates them in place on every Refresh to avoid allocation churn.
//
// Rendering order (back to front): lines → dots → labels.
// This guarantees dots are always drawn on top of connector lines.
//
// Connector line geometry:
//
//	Normal (neither endpoint disabled):
//	  x     = centerX[i]
//	  width = centerX[i+1] - centerX[i]         full span
//
//	Source active, destination disabled (left stub):
//	  x     = centerX[i]
//	  width = fullWidth / 2                      stops at midpoint
//
//	Source disabled, destination active (right stub):
//	  x     = centerX[i] + fullWidth/2           starts at midpoint
//	  width = fullWidth / 2
//
//	Both disabled:
//	  zero size, transparent
//
// Connector line colour:
//
//	Left stub  → active if src Visited,              else inactive
//	Right stub → active if dst Visited or Current,   else inactive
//	Normal     → active if src Visited and dst Visited/Current, else inactive
//
// Because line geometry depends on step state, Refresh replays Layout with
// the cached size so toggling a step repositions its adjacent lines immediately.
type barRenderer struct {
	bar  *Bar
	size fyne.Size // last size passed to Layout; replayed by Refresh

	lines   []*canvas.Rectangle
	dots    []*canvas.Circle
	labels  []*canvas.Text
	objects []fyne.CanvasObject
}

// newBarRenderer constructs a renderer and allocates canvas objects.
func newBarRenderer(b *Bar) *barRenderer {
	r := &barRenderer{bar: b}
	r.rebuild()
	return r
}

// ---------------------------------------------------------------------------
// fyne.WidgetRenderer interface
// ---------------------------------------------------------------------------

// Objects returns all canvas objects owned by this renderer.
func (r *barRenderer) Objects() []fyne.CanvasObject { return r.objects }

// Destroy is a no-op; objects are garbage-collected naturally.
func (r *barRenderer) Destroy() {}

// MinSize delegates to the widget.
func (r *barRenderer) MinSize() fyne.Size { return r.bar.MinSize() }

// Refresh re-layouts then recolours all canvas objects.
func (r *barRenderer) Refresh() {
	if len(r.dots) != len(r.bar.Steps) {
		r.rebuild()
	}
	r.Layout(r.size)

	rc := r.bar.resolve()
	n := len(r.bar.Steps)
	for i, step := range r.bar.Steps {
		r.refreshDot(i, rc.dotColor(step.State))
		r.refreshLabel(i, step.Label, rc.labelColor(step.State))
		r.refreshLine(i, n, step.State, rc)
	}
}

// Layout positions and sizes all canvas objects. The size is cached so
// Refresh can replay it after state changes.
func (r *barRenderer) Layout(size fyne.Size) {
	r.size = size

	b := r.bar
	n := len(b.Steps)
	if n == 0 {
		return
	}

	stepW := size.Width / float32(n)
	dotR := b.DotDiameter / 2
	dotTop := b.TopPadding
	dotCenterY := dotTop + dotR
	lineY := dotCenterY - b.LineThickness/2
	labelTop := dotTop + b.DotDiameter + theme.InnerPadding()
	labelH := b.TextSize + theme.InnerPadding()

	for i := range b.Steps {
		centerX := stepW*float32(i) + stepW/2

		r.dots[i].Move(fyne.NewPos(centerX-dotR, dotTop))
		r.dots[i].Resize(fyne.NewSize(b.DotDiameter, b.DotDiameter))

		r.labels[i].Move(fyne.NewPos(stepW*float32(i), labelTop))
		r.labels[i].Resize(fyne.NewSize(stepW, labelH))

		if i == n-1 {
			r.lines[i].Move(fyne.NewPos(0, 0))
			r.lines[i].Resize(fyne.NewSize(0, 0))
			continue
		}

		r.layoutLine(i, centerX, lineY, stepW*float32(i+1)+stepW/2)
	}
}

// ---------------------------------------------------------------------------
// Layout helpers
// ---------------------------------------------------------------------------

// layoutLine positions and sizes line[i] between centerX and nextCenterX,
// applying the half-width stub geometry when either endpoint is disabled.
func (r *barRenderer) layoutLine(i int, centerX, lineY, nextCenterX float32) {
	b := r.bar
	fullWidth := nextCenterX - centerX
	halfWidth := fullWidth / 2

	srcDisabled := b.Steps[i].State == StepDisabled
	dstDisabled := b.Steps[i+1].State == StepDisabled

	switch {
	case srcDisabled && dstDisabled:
		r.lines[i].Move(fyne.NewPos(0, 0))
		r.lines[i].Resize(fyne.NewSize(0, 0))

	case dstDisabled:
		// Left stub: stops at midpoint.
		r.lines[i].Move(fyne.NewPos(centerX, lineY))
		r.lines[i].Resize(fyne.NewSize(halfWidth, b.LineThickness))

	case srcDisabled:
		// Right stub: starts at midpoint.
		r.lines[i].Move(fyne.NewPos(centerX+halfWidth, lineY))
		r.lines[i].Resize(fyne.NewSize(halfWidth, b.LineThickness))

	default:
		r.lines[i].Move(fyne.NewPos(centerX, lineY))
		r.lines[i].Resize(fyne.NewSize(fullWidth, b.LineThickness))
	}
}

// ---------------------------------------------------------------------------
// Refresh helpers
// ---------------------------------------------------------------------------

func (r *barRenderer) refreshDot(i int, col color.Color) {
	r.dots[i].FillColor = col
	r.dots[i].StrokeColor = color.Transparent
	r.dots[i].StrokeWidth = 0
	r.dots[i].Refresh()
}

func (r *barRenderer) refreshLabel(i int, text string, col color.Color) {
	r.labels[i].Text = text
	r.labels[i].TextSize = r.bar.TextSize
	r.labels[i].Color = col
	r.labels[i].Refresh()
}

// refreshLine sets the colour of line[i].
//
//	Both disabled  → transparent
//	Left stub      → active if src Visited, else inactive
//	Right stub     → active if dst Visited or Current, else inactive
//	Normal         → active if src Visited and dst Visited/Current, else inactive
func (r *barRenderer) refreshLine(i, n int, src StepState, rc resolvedColors) {
	if i == n-1 {
		r.setLineColor(i, color.Transparent)
		return
	}

	dst := r.bar.Steps[i+1].State

	switch {
	case src == StepDisabled && dst == StepDisabled:
		r.setLineColor(i, color.Transparent)

	case dst == StepDisabled:
		if src == StepVisited {
			r.setLineColor(i, rc.active)
		} else {
			r.setLineColor(i, rc.inactive)
		}

	case src == StepDisabled:
		if dst == StepVisited || dst == StepCurrent {
			r.setLineColor(i, rc.active)
		} else {
			r.setLineColor(i, rc.inactive)
		}

	default:
		r.setLineColor(i, rc.lineColor(src, dst))
	}
}

// setLineColor applies col to line[i] and calls Refresh on the rectangle.
func (r *barRenderer) setLineColor(i int, col color.Color) {
	r.lines[i].FillColor = col
	r.lines[i].StrokeColor = color.Transparent
	r.lines[i].Refresh()
}

// ---------------------------------------------------------------------------
// Object management
// ---------------------------------------------------------------------------

// rebuild allocates or trims canvas-object slices to match the current step
// count and reconstructs the flat objects slice in render order.
func (r *barRenderer) rebuild() {
	n := len(r.bar.Steps)
	r.lines = grow(r.lines, n, func() *canvas.Rectangle {
		return canvas.NewRectangle(color.Transparent)
	})
	r.dots = grow(r.dots, n, func() *canvas.Circle {
		c := canvas.NewCircle(color.NRGBA{R: 128, G: 128, B: 128, A: 255})
		c.StrokeWidth = 0
		return c
	})
	r.labels = grow(r.labels, n, func() *canvas.Text {
		t := canvas.NewText("", color.White)
		t.Alignment = fyne.TextAlignCenter
		return t
	})

	r.objects = r.objects[:0]
	for _, l := range r.lines {
		r.objects = append(r.objects, l)
	}
	for _, d := range r.dots {
		r.objects = append(r.objects, d)
	}
	for _, lbl := range r.labels {
		r.objects = append(r.objects, lbl)
	}
}

// grow extends slice s to length n using factory to create new elements,
// then trims it to exactly n. Existing elements are reused.
func grow[T any](s []T, n int, factory func() T) []T {
	for len(s) < n {
		s = append(s, factory())
	}
	return s[:n]
}
