// Package termtheme holds the palette and the layout primitives that
// BONNIE's full-screen terminal interfaces share. `bonnie runs`
// (internal/runsui) and `bonnie eval` (internal/evalui) draw with it, so the
// two speak one visual language: pink for BONNIE itself, cyan for tools and
// models, and green, amber and red for results. The colors match the ones
// that `bonnie chat` (internal/tui) uses.
package termtheme

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// The palette. Each value is an ANSI 256-color index.
var (
	// Accent is BONNIE's pink: focused borders, keys and titles.
	Accent = lipgloss.Color("205")
	// Border is the border of a panel that does not have the focus.
	Border = lipgloss.Color("240")
	// Muted is secondary text.
	Muted = lipgloss.Color("243")
	// Faint is the least important text and the empty part of a bar.
	Faint = lipgloss.Color("238")
	// Text is primary text.
	Text = lipgloss.Color("252")
	// Cyan marks tools, models and work in progress.
	Cyan = lipgloss.Color("81")
	// Blue marks a model call.
	Blue = lipgloss.Color("39")
	// Green marks success.
	Green = lipgloss.Color("42")
	// Yellow marks a wait or a partial result.
	Yellow = lipgloss.Color("221")
	// Red marks a failure.
	Red = lipgloss.Color("203")
	// Orange marks a cancellation.
	Orange = lipgloss.Color("209")
	// Purple marks an interruption or an unknown outcome.
	Purple = lipgloss.Color("141")
	// Select is the background of the selected row in the focused panel.
	Select = lipgloss.Color("237")
	// SelectUnfocused is the background of the selected row in a panel
	// that does not have the focus.
	SelectUnfocused = lipgloss.Color("236")
)

// Panel draws a rounded box of exactly w×h cells with title set into the
// top border and footer into the bottom one. body is cut or padded to fit,
// so a panel never pushes its neighbours out of place. A box smaller than
// 4×2 cells is the empty string.
func Panel(title, footer, body string, w, h int, focused bool) string {
	if w < 4 || h < 2 {
		return ""
	}
	bc := Border
	if focused {
		bc = Accent
	}
	border := lipgloss.NewStyle().Foreground(bc)
	inner := w - 2

	top := border.Render("╭" + strings.Repeat("─", inner) + "╮")
	if title != "" {
		t := ansi.Truncate(" "+title+" ", inner-1, "…")
		if focused {
			t = lipgloss.NewStyle().Foreground(Accent).Bold(true).Render(t)
		}
		top = border.Render("╭─") + t + border.Render(strings.Repeat("─", max(0, inner-1-ansi.StringWidth(t)))+"╮")
	}

	bottom := border.Render("╰" + strings.Repeat("─", inner) + "╯")
	if footer != "" {
		f := ansi.Truncate(" "+footer+" ", inner-1, "…")
		bottom = border.Render("╰"+strings.Repeat("─", max(0, inner-1-ansi.StringWidth(f)))) + f + border.Render("─╯")
	}

	lines := strings.Split(body, "\n")
	out := make([]string, 0, h)
	out = append(out, top)
	side := border.Render("│")
	for i := range h - 2 {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		out = append(out, side+Fit(line, inner)+side)
	}
	out = append(out, bottom)
	return strings.Join(out, "\n")
}

// Fit cuts or pads a styled line to exactly w cells.
func Fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = ansi.Truncate(s, w, "…")
	if pad := w - ansi.StringWidth(s); pad > 0 {
		s += strings.Repeat(" ", pad)
	}
	return s
}

// Row draws left and right on one line of width w, with right flush against
// the edge. The left part gives way first.
func Row(left, right string, w int) string {
	rw := ansi.StringWidth(right)
	if rw >= w {
		return Fit(right, w)
	}
	return Fit(left, w-rw-1) + " " + right
}

// Highlight paints a selected line across its full width.
func Highlight(line string, w int, focused bool) string {
	bg := Select
	if !focused {
		bg = SelectUnfocused
	}
	// Re-apply the background after every reset inside the line, so styled
	// fragments keep the selection color.
	plain := Fit(line, w)
	on := lipgloss.NewStyle().Background(bg).Render("x")
	prefix := on[:strings.Index(on, "x")]
	return prefix + strings.ReplaceAll(plain, ansi.ResetStyle, ansi.ResetStyle+prefix) + ansi.ResetStyle
}

// OneLine folds s onto one line and caps it at n cells.
func OneLine(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if n <= 0 {
		return ""
	}
	return ansi.Truncate(s, n, "…")
}
