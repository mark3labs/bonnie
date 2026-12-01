package runsui

import (
	"fmt"
	"image/color"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/mark3labs/bonnie/internal/termtheme"
	"github.com/mark3labs/bonnie/runtime"
)

// The styles of `bonnie runs`. The palette and the layout primitives are in
// internal/termtheme, which internal/runsui and internal/evalui share.
var (
	sAccent  = lipgloss.NewStyle().Foreground(termtheme.Accent)
	sBold    = lipgloss.NewStyle().Bold(true)
	sMuted   = lipgloss.NewStyle().Foreground(termtheme.Muted)
	sFaint   = lipgloss.NewStyle().Foreground(termtheme.Faint)
	sText    = lipgloss.NewStyle().Foreground(termtheme.Text)
	sCyan    = lipgloss.NewStyle().Foreground(termtheme.Cyan)
	sBlue    = lipgloss.NewStyle().Foreground(termtheme.Blue)
	sGreen   = lipgloss.NewStyle().Foreground(termtheme.Green)
	sYellow  = lipgloss.NewStyle().Foreground(termtheme.Yellow)
	sRed     = lipgloss.NewStyle().Foreground(termtheme.Red)
	sPurple  = lipgloss.NewStyle().Foreground(termtheme.Purple)
	sKey     = lipgloss.NewStyle().Foreground(termtheme.Accent).Bold(true)
	sLabel   = lipgloss.NewStyle().Foreground(termtheme.Muted).Width(12)
	sReason  = lipgloss.NewStyle().Foreground(termtheme.Muted).Italic(true)
	sBadgeOn = lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(termtheme.Accent).Bold(true).Padding(0, 1)
	// sSelection marks text selected with the mouse, as internal/tui does.
	sSelection = lipgloss.NewStyle().Reverse(true)
)

// stateColor is the color of a run state everywhere it appears.
func stateColor(s runtime.RunState) color.Color {
	switch s {
	case runtime.RunRunning:
		return termtheme.Cyan
	case runtime.RunWaiting:
		return termtheme.Yellow
	case runtime.RunCompleted:
		return termtheme.Green
	case runtime.RunFailed:
		return termtheme.Red
	case runtime.RunCancelled:
		return termtheme.Orange
	case runtime.RunInterrupted:
		return termtheme.Purple
	default:
		return termtheme.Muted
	}
}

// stateGlyph is a one-cell mark for a run state. A running run takes the
// spinner frame instead, so the listing shows motion where work happens.
func stateGlyph(s runtime.RunState, spin string) string {
	g := "○"
	switch s {
	case runtime.RunRunning:
		g = spin
	case runtime.RunWaiting:
		g = "◆"
	case runtime.RunCompleted:
		g = "✓"
	case runtime.RunFailed:
		g = "✗"
	case runtime.RunCancelled:
		g = "⊘"
	case runtime.RunInterrupted:
		g = "↯"
	case runtime.RunRetired:
		g = "▪"
	}
	return lipgloss.NewStyle().Foreground(stateColor(s)).Render(g)
}

func stateBadge(s runtime.RunState) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("0")).Background(stateColor(s)).Bold(true).Padding(0, 1).Render(string(s))
}

func spanColor(sp Span) color.Color {
	switch sp.Status {
	case StatusError:
		return termtheme.Red
	case StatusUnknown:
		return termtheme.Purple
	}
	switch sp.Kind {
	case SpanAgent:
		return termtheme.Accent
	case SpanChat:
		return termtheme.Blue
	case SpanTool:
		return termtheme.Green
	case SpanSuspend:
		return termtheme.Yellow
	default:
		return termtheme.Muted
	}
}

// ago is a compact relative time: "now", "42s", "5m", "3h", "2d", or a date.
func ago(t, now time.Time) string {
	if t.IsZero() {
		return "—"
	}
	d := now.Sub(t)
	switch {
	case d < 5*time.Second:
		return "now"
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	default:
		return t.Local().Format("Jan 02")
	}
}

// dur formats a duration with two significant units at most.
func dur(d time.Duration) string {
	switch {
	case d <= 0:
		return "0s"
	case d < time.Millisecond:
		return fmt.Sprintf("%dµs", d.Microseconds())
	case d < time.Second:
		return fmt.Sprintf("%dms", d.Milliseconds())
	case d < time.Minute:
		return fmt.Sprintf("%.1fs", d.Seconds())
	case d < time.Hour:
		return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh%02dm", int(d.Hours()), int(d.Minutes())%60)
	default:
		return fmt.Sprintf("%dd%02dh", int(d.Hours()/24), int(d.Hours())%24)
	}
}
