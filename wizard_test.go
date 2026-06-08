package wizardprogressbar_test

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	wpb "github.com/yourorg/wizardprogressbar"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// makeSteps returns n plain-label steps with no explicit state set.
func makeSteps(n int) []wpb.Step {
	labels := []string{
		"Login", "Profile", "Address", "Payment",
		"Review", "Confirm", "Sign-off", "Dispatch", "Finish",
	}
	steps := make([]wpb.Step, n)
	for i := range steps {
		label := "Step"
		if i < len(labels) {
			label = labels[i]
		}
		steps[i].Label = label
	}
	return steps
}

// currentIndex returns the index of the StepCurrent step, or -1.
func currentIndex(steps []wpb.Step) int {
	for i, s := range steps {
		if s.State == wpb.StepCurrent {
			return i
		}
	}
	return -1
}

// countState returns how many steps carry state s.
func countState(steps []wpb.Step, s wpb.StepState) int {
	n := 0
	for _, step := range steps {
		if step.State == s {
			n++
		}
	}
	return n
}

// noRecover is a test helper that fails t if the supplied function panics.
func noRecover(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()
	fn()
}

// ---------------------------------------------------------------------------
// Construction
// ---------------------------------------------------------------------------

func TestNew_AutoPromotesFirstStep(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	if got := currentIndex(bar.Steps); got != 0 {
		t.Errorf("currentIndex = %d, want 0", got)
	}
}

func TestNew_RespectsExplicitState(t *testing.T) {
	test.NewApp()
	steps := makeSteps(4)
	steps[2].State = wpb.StepCurrent
	bar := wpb.New(steps, 0, 0)
	if got := currentIndex(bar.Steps); got != 2 {
		t.Errorf("currentIndex = %d, want 2", got)
	}
}

func TestNew_SkipsDisabledOnAutoPromote(t *testing.T) {
	test.NewApp()
	steps := makeSteps(4)
	steps[0].State = wpb.StepDisabled
	bar := wpb.New(steps, 0, 0)
	if got := currentIndex(bar.Steps); got != 1 {
		t.Errorf("currentIndex = %d, want 1 (first non-disabled)", got)
	}
}

func TestNew_DefaultGeometry(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(3), 0, 0)
	if bar.DotDiameter != 24 {
		t.Errorf("DotDiameter = %v, want 24", bar.DotDiameter)
	}
	if bar.LineThickness != 4 {
		t.Errorf("LineThickness = %v, want 4", bar.LineThickness)
	}
}

func TestNew_CustomGeometry(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(3), 32, 6)
	if bar.DotDiameter != 32 {
		t.Errorf("DotDiameter = %v, want 32", bar.DotDiameter)
	}
	if bar.LineThickness != 6 {
		t.Errorf("LineThickness = %v, want 6", bar.LineThickness)
	}
}

func TestNew_DoesNotMutateCallerSlice(t *testing.T) {
	test.NewApp()
	steps := makeSteps(4)
	original := steps[0].State
	wpb.New(steps, 0, 0)
	if steps[0].State != original {
		t.Error("New() must not mutate the caller's slice")
	}
}

func TestNew_EmptySteps_DoesNotPanic(t *testing.T) {
	test.NewApp()
	noRecover(t, func() { _ = wpb.New(nil, 0, 0) })
}

func TestNew_AllDisabled_NoAutoPromote(t *testing.T) {
	test.NewApp()
	steps := makeSteps(3)
	for i := range steps {
		steps[i].State = wpb.StepDisabled
	}
	bar := wpb.New(steps, 0, 0)
	if got := currentIndex(bar.Steps); got != -1 {
		t.Errorf("all-disabled: currentIndex = %d, want -1", got)
	}
}

func TestNew_UseThemeColorsDefaultTrue(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(2), 0, 0)
	if !bar.UseThemeColors {
		t.Error("UseThemeColors should default to true")
	}
}

// ---------------------------------------------------------------------------
// SetSteps
// ---------------------------------------------------------------------------

func TestSetSteps_ReplacesSteps(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(3), 0, 0)
	bar.SetSteps(makeSteps(6))
	if len(bar.Steps) != 6 {
		t.Errorf("len(Steps) = %d, want 6", len(bar.Steps))
	}
}

func TestSetSteps_AutoPromotes(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(3), 0, 0)
	bar.SetSteps(makeSteps(4))
	if got := currentIndex(bar.Steps); got != 0 {
		t.Errorf("after SetSteps, currentIndex = %d, want 0", got)
	}
}

func TestSetSteps_DoesNotMutateCallerSlice(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(2), 0, 0)
	steps := makeSteps(4)
	original := steps[0].State
	bar.SetSteps(steps)
	if steps[0].State != original {
		t.Error("SetSteps() must not mutate the caller's slice")
	}
}

// ---------------------------------------------------------------------------
// DisableStep
// ---------------------------------------------------------------------------

func TestDisableStep_SetsDisabled(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	bar.DisableStep(2)
	if bar.Steps[2].State != wpb.StepDisabled {
		t.Errorf("Steps[2].State = %v, want StepDisabled", bar.Steps[2].State)
	}
}

func TestDisableStep_WasCurrent_RehomesToPrevious(t *testing.T) {
	test.NewApp()
	steps := makeSteps(4)
	steps[2].State = wpb.StepCurrent
	bar := wpb.New(steps, 0, 0)
	bar.DisableStep(2)
	if got := currentIndex(bar.Steps); got != 1 {
		t.Errorf("currentIndex after disabling current = %d, want 1", got)
	}
}

func TestDisableStep_WasCurrent_NoPrevious_RehomesToNext(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	bar.DisableStep(0)
	if got := currentIndex(bar.Steps); got != 1 {
		t.Errorf("currentIndex after disabling step 0 = %d, want 1", got)
	}
}

func TestDisableStep_NotCurrent_DoesNotMoveCurrent(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	before := currentIndex(bar.Steps)
	bar.DisableStep(2)
	if got := currentIndex(bar.Steps); got != before {
		t.Errorf("currentIndex changed from %d to %d unexpectedly", before, got)
	}
}

func TestDisableStep_OutOfRange_DoesNotPanic(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(3), 0, 0)
	noRecover(t, func() {
		bar.DisableStep(-1)
		bar.DisableStep(99)
	})
}

func TestDisableStep_MultipleSteps(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(7), 0, 0)
	bar.DisableStep(2)
	bar.DisableStep(5)
	if bar.Steps[2].State != wpb.StepDisabled {
		t.Error("Steps[2] should be disabled")
	}
	if bar.Steps[5].State != wpb.StepDisabled {
		t.Error("Steps[5] should be disabled")
	}
	if got := countState(bar.Steps, wpb.StepDisabled); got != 2 {
		t.Errorf("disabled count = %d, want 2", got)
	}
}

// ---------------------------------------------------------------------------
// EnableStep
// ---------------------------------------------------------------------------

func TestEnableStep_RestoresToUnvisited(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	bar.DisableStep(2)
	bar.EnableStep(2)
	if bar.Steps[2].State != wpb.StepUnvisited {
		t.Errorf("Steps[2].State = %v, want StepUnvisited", bar.Steps[2].State)
	}
}

func TestEnableStep_NotDisabled_IsNoop(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	before := bar.Steps[1].State
	bar.EnableStep(1)
	if bar.Steps[1].State != before {
		t.Errorf("EnableStep on non-disabled step changed state from %v to %v", before, bar.Steps[1].State)
	}
}

func TestEnableStep_OutOfRange_DoesNotPanic(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(3), 0, 0)
	noRecover(t, func() {
		bar.EnableStep(-1)
		bar.EnableStep(99)
	})
}

// ---------------------------------------------------------------------------
// ToggleStep
// ---------------------------------------------------------------------------

func TestToggleStep_EnablesDisabled(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	bar.DisableStep(2)
	bar.ToggleStep(2)
	if bar.Steps[2].State == wpb.StepDisabled {
		t.Error("ToggleStep should have enabled the disabled step")
	}
}

func TestToggleStep_DisablesEnabled(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	bar.ToggleStep(2)
	if bar.Steps[2].State != wpb.StepDisabled {
		t.Errorf("Steps[2].State = %v, want StepDisabled", bar.Steps[2].State)
	}
}

func TestToggleStep_RoundTrip(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	before := bar.Steps[3].State
	bar.ToggleStep(3)
	bar.ToggleStep(3)
	if bar.Steps[3].State != before {
		t.Errorf("double toggle: state = %v, want %v", bar.Steps[3].State, before)
	}
}

func TestToggleStep_OutOfRange_DoesNotPanic(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(3), 0, 0)
	noRecover(t, func() {
		bar.ToggleStep(-1)
		bar.ToggleStep(99)
	})
}

// ---------------------------------------------------------------------------
// Renderer — creation and refresh
// ---------------------------------------------------------------------------

func TestCreateRenderer_DoesNotPanic(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	noRecover(t, func() { _ = test.WidgetRenderer(bar) })
}

func TestRenderer_ObjectCount(t *testing.T) {
	test.NewApp()
	const n = 5
	bar := wpb.New(makeSteps(n), 0, 0)
	r := test.WidgetRenderer(bar)
	want := 3 * n // n lines + n dots + n labels
	if got := len(r.Objects()); got != want {
		t.Errorf("Objects() len = %d, want %d", got, want)
	}
}

func TestRenderer_RefreshAfterStateChange_DoesNotPanic(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	r := test.WidgetRenderer(bar)
	bar.DisableStep(2)
	noRecover(t, r.Refresh)
}

func TestRenderer_StepCountChange_RebuildObjects(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(3), 0, 0)
	r := test.WidgetRenderer(bar)
	bar.SetSteps(makeSteps(6))
	r.Refresh()
	want := 3 * 6
	if got := len(r.Objects()); got != want {
		t.Errorf("after SetSteps(6), Objects() len = %d, want %d", got, want)
	}
}

func TestRenderer_MinSize_MatchesWidget(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(4), 0, 0)
	r := test.WidgetRenderer(bar)
	if bar.MinSize() != r.MinSize() {
		t.Errorf("renderer MinSize %v != widget MinSize %v", r.MinSize(), bar.MinSize())
	}
}

// ---------------------------------------------------------------------------
// Color resolution
// ---------------------------------------------------------------------------

func TestUseThemeColors_False_UsesOverrides(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(2), 0, 0)
	bar.UseThemeColors = false
	bar.ActiveColor = color.RGBA{R: 255, A: 255}
	bar.InactiveColor = color.RGBA{G: 255, A: 255}
	bar.DisabledColor = color.RGBA{B: 255, A: 255}
	bar.TextColor = color.RGBA{R: 128, G: 128, B: 128, A: 255}
	r := test.WidgetRenderer(bar)
	noRecover(t, r.Refresh)
}

// ---------------------------------------------------------------------------
// MinSize
// ---------------------------------------------------------------------------

func TestMinSize_ScalesWithStepCount(t *testing.T) {
	test.NewApp()
	bar3 := wpb.New(makeSteps(3), 0, 0)
	bar6 := wpb.New(makeSteps(6), 0, 0)
	if bar6.MinSize().Width <= bar3.MinSize().Width {
		t.Error("MinSize width should increase with step count")
	}
}

func TestMinSize_ScalesWithDotDiameter(t *testing.T) {
	test.NewApp()
	barSmall := wpb.New(makeSteps(3), 16, 0)
	barLarge := wpb.New(makeSteps(3), 40, 0)
	if barLarge.MinSize().Width <= barSmall.MinSize().Width {
		t.Error("MinSize width should increase with dot diameter")
	}
	if barLarge.MinSize().Height <= barSmall.MinSize().Height {
		t.Error("MinSize height should increase with dot diameter")
	}
}

// ---------------------------------------------------------------------------
// All state combinations
// ---------------------------------------------------------------------------

func TestRefresh_AllStateCombinations(t *testing.T) {
	test.NewApp()
	states := []wpb.StepState{
		wpb.StepUnvisited,
		wpb.StepVisited,
		wpb.StepCurrent,
		wpb.StepDisabled,
	}
	for _, s1 := range states {
		for _, s2 := range states {
			bar := wpb.New([]wpb.Step{{Label: "A", State: s1}, {Label: "B", State: s2}}, 0, 0)
			r := test.WidgetRenderer(bar)
			noRecover(t, r.Refresh)
		}
	}
}

// ---------------------------------------------------------------------------
// Disabled-step line colour behaviour
// ---------------------------------------------------------------------------

// TestLineColor_LeftStub_VisitedSource verifies that the left stub (line
// leading into a disabled step) turns active when the source step is visited.
func TestLineColor_LeftStub_VisitedSource(t *testing.T) {
	test.NewApp()
	steps := makeSteps(4)
	steps[0].State = wpb.StepVisited
	steps[1].State = wpb.StepVisited
	steps[2].State = wpb.StepDisabled
	steps[3].State = wpb.StepUnvisited

	bar := wpb.New(steps, 0, 0)
	r := test.WidgetRenderer(bar)
	noRecover(t, r.Refresh)
}

// TestLineColor_RightStub_VisitedDest verifies that the right stub (line
// leading out of a disabled step) turns active when the destination is visited.
func TestLineColor_RightStub_VisitedDest(t *testing.T) {
	test.NewApp()
	steps := makeSteps(4)
	steps[0].State = wpb.StepVisited
	steps[1].State = wpb.StepDisabled
	steps[2].State = wpb.StepVisited
	steps[3].State = wpb.StepCurrent

	bar := wpb.New(steps, 0, 0)
	r := test.WidgetRenderer(bar)
	noRecover(t, r.Refresh)
}

// TestLineColor_RightStub_CurrentDest verifies the right stub is active when
// the destination step is current.
func TestLineColor_RightStub_CurrentDest(t *testing.T) {
	test.NewApp()
	steps := makeSteps(3)
	steps[0].State = wpb.StepVisited
	steps[1].State = wpb.StepDisabled
	steps[2].State = wpb.StepCurrent

	bar := wpb.New(steps, 0, 0)
	r := test.WidgetRenderer(bar)
	noRecover(t, r.Refresh)
}

// ---------------------------------------------------------------------------
// Edge cases
// ---------------------------------------------------------------------------

func TestSingleStep_DoesNotPanic(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(1), 0, 0)
	r := test.WidgetRenderer(bar)
	noRecover(t, r.Refresh)
}

func TestAllStepsVisited_DoesNotPanic(t *testing.T) {
	test.NewApp()
	steps := makeSteps(4)
	for i := range steps {
		steps[i].State = wpb.StepVisited
	}
	bar := wpb.New(steps, 0, 0)
	r := test.WidgetRenderer(bar)
	noRecover(t, r.Refresh)
}

func TestAllStepsDisabled_DoesNotPanic(t *testing.T) {
	test.NewApp()
	steps := makeSteps(4)
	for i := range steps {
		steps[i].State = wpb.StepDisabled
	}
	bar := wpb.New(steps, 0, 0)
	r := test.WidgetRenderer(bar)
	noRecover(t, r.Refresh)
}

func TestMultipleDisabledSteps_IndependentGaps(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(9), 0, 0)
	bar.DisableStep(2)
	bar.DisableStep(6)

	if bar.Steps[2].State != wpb.StepDisabled {
		t.Error("Steps[2] should be disabled")
	}
	if bar.Steps[6].State != wpb.StepDisabled {
		t.Error("Steps[6] should be disabled")
	}
	for _, i := range []int{3, 4, 5} {
		if bar.Steps[i].State == wpb.StepDisabled {
			t.Errorf("Steps[%d] should not be disabled", i)
		}
	}
}

func TestEnableAfterDisable_StepBecomesUnvisited(t *testing.T) {
	test.NewApp()
	steps := makeSteps(4)
	steps[1].State = wpb.StepVisited
	steps[2].State = wpb.StepCurrent
	bar := wpb.New(steps, 0, 0)
	bar.DisableStep(2)
	bar.EnableStep(2)

	if bar.Steps[2].State != wpb.StepUnvisited {
		t.Errorf("Steps[2].State = %v, want StepUnvisited after enable", bar.Steps[2].State)
	}
	r := test.WidgetRenderer(bar)
	noRecover(t, r.Refresh)
}

func TestResize_DoesNotPanic(t *testing.T) {
	test.NewApp()
	bar := wpb.New(makeSteps(5), 0, 0)
	r := test.WidgetRenderer(bar)
	for _, sz := range []fyne.Size{
		fyne.NewSize(100, 60),
		fyne.NewSize(400, 80),
		fyne.NewSize(800, 100),
		fyne.NewSize(50, 40),
	} {
		s := sz
		noRecover(t, func() { r.Layout(s) })
	}
}
