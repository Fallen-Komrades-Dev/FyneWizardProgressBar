package wizardprogressbar

import (
	"image/color"

	"fyne.io/fyne/v2/theme"
)

// ---------------------------------------------------------------------------
// Color resolution
// ---------------------------------------------------------------------------

// resolvedColors caches the four colours needed for a single paint pass so
// that theme lookups are performed once per Refresh rather than once per step.
type resolvedColors struct {
	active   color.Color
	inactive color.Color
	disabled color.Color
	text     color.Color
}

// resolve returns the colours for the current paint pass. Theme colours are
// used when UseThemeColors is true or an override field is nil.
func (b *Bar) resolve() resolvedColors {
	return resolvedColors{
		active:   pickColor(b.UseThemeColors, b.ActiveColor, theme.Color(theme.ColorNamePrimary)),
		inactive: pickColor(b.UseThemeColors, b.InactiveColor, theme.Color(theme.ColorNamePlaceHolder)),
		disabled: pickColor(b.UseThemeColors, b.DisabledColor, theme.Color(theme.ColorNameDisabled)),
		text:     pickColor(b.UseThemeColors, b.TextColor, theme.Color(theme.ColorNameForeground)),
	}
}

// pickColor returns fallback when useTheme is true or override is nil;
// otherwise it returns override.
func pickColor(useTheme bool, override, fallback color.Color) color.Color {
	if useTheme || override == nil {
		return fallback
	}
	return override
}

// dotColor returns the fill colour for a dot in state s.
func (rc resolvedColors) dotColor(s StepState) color.Color {
	switch s {
	case StepVisited, StepCurrent:
		return rc.active
	case StepDisabled:
		return rc.disabled
	default:
		return rc.inactive
	}
}

// labelColor returns the text colour for a label in state s.
func (rc resolvedColors) labelColor(s StepState) color.Color {
	switch s {
	case StepCurrent:
		return rc.active
	case StepVisited:
		return rc.text
	case StepDisabled:
		return rc.disabled
	default:
		return rc.inactive
	}
}

// lineColor returns the colour for a normal (non-disabled) connector line.
// src and dst are guaranteed non-disabled by the caller.
func (rc resolvedColors) lineColor(src, dst StepState) color.Color {
	if src == StepVisited && (dst == StepVisited || dst == StepCurrent) {
		return rc.active
	}
	return rc.inactive
}
