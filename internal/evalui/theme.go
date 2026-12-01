package evalui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/mark3labs/bonnie/internal/termtheme"
)

// The styles of `bonnie eval`. The palette and the layout primitives are in
// internal/termtheme, which internal/runsui and internal/evalui share.
var (
	sAccent = lipgloss.NewStyle().Foreground(termtheme.Accent)
	sMuted  = lipgloss.NewStyle().Foreground(termtheme.Muted)
	sFaint  = lipgloss.NewStyle().Foreground(termtheme.Faint)
	sText   = lipgloss.NewStyle().Foreground(termtheme.Text)
	sCyan   = lipgloss.NewStyle().Foreground(termtheme.Cyan)
	sGreen  = lipgloss.NewStyle().Foreground(termtheme.Green)
	sYellow = lipgloss.NewStyle().Foreground(termtheme.Yellow)
	sRed    = lipgloss.NewStyle().Foreground(termtheme.Red)
	sPurple = lipgloss.NewStyle().Foreground(termtheme.Purple)
	sKey    = lipgloss.NewStyle().Foreground(termtheme.Accent).Bold(true)
	sReason = lipgloss.NewStyle().Foreground(termtheme.Muted).Italic(true)
	// sSelection marks text selected with the mouse, as internal/runsui
	// does.
	sSelection = lipgloss.NewStyle().Reverse(true)
)

// resultColor is the color of an eval status.
func resultColor(status string) color.Color {
	switch status {
	case StatusPass:
		return termtheme.Green
	case StatusFail:
		return termtheme.Red
	case StatusRunning:
		return termtheme.Cyan
	}
	return termtheme.Muted
}

// resultGlyph is a one-cell mark for an eval status. A running eval takes
// the spinner frame, so the list shows motion where work happens.
func resultGlyph(status, spin string) string {
	g := "○"
	switch status {
	case StatusPass:
		g = "✓"
	case StatusFail:
		g = "✗"
	case StatusSkip:
		g = "⊘"
	case StatusRunning:
		g = spin
	}
	return lipgloss.NewStyle().Foreground(resultColor(status)).Render(g)
}

// scoreColor is the color of a score status.
func scoreColor(status string) color.Color {
	switch status {
	case "passed":
		return termtheme.Green
	case "scored":
		return termtheme.Yellow
	case "failed":
		return termtheme.Red
	}
	return termtheme.Muted
}

func badge(text string, c color.Color) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(c).Bold(true).Padding(0, 1).Render(text)
}

// bar draws value from 0 to 1 in w cells, with a mark at the threshold.
func bar(rep Report, w int) string {
	if w < 3 {
		return ""
	}
	fill := int(rep.Value*float64(w) + 0.5)
	mark := -1
	switch {
	case rep.Min != nil:
		mark = int(*rep.Min*float64(w) + 0.5)
	case rep.Max != nil:
		mark = int(*rep.Max*float64(w) + 0.5)
	}
	on := lipgloss.NewStyle().Foreground(scoreColor(rep.Status))
	var b strings.Builder
	for i := range w {
		switch {
		case i == mark || (i == w-1 && mark == w):
			b.WriteString(sText.Render("│"))
		case i < fill:
			b.WriteString(on.Render("━"))
		default:
			b.WriteString(sFaint.Render("━"))
		}
	}
	return b.String()
}

// wrap breaks text into lines of at most w cells, with each line styled.
func wrap(text string, w int, style lipgloss.Style) []string {
	if w <= 0 {
		return nil
	}
	return strings.Split(style.Width(w).Render(text), "\n")
}

func seconds(s float64) string {
	if s >= 60 {
		return fmt.Sprintf("%dm%02ds", int(s)/60, int(s)%60)
	}
	return fmt.Sprintf("%.1fs", s)
}
