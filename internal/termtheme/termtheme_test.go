package termtheme

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// A panel is exactly w×h cells whatever its body holds, so a long line or a
// long title never pushes a neighbouring panel out of place.
func TestPanelIsExactSize(t *testing.T) {
	t.Parallel()
	body := strings.Repeat("wide ", 40) + "\n" + strings.Repeat("line\n", 30)
	for _, focused := range []bool{false, true} {
		for _, size := range [][2]int{{4, 2}, {20, 5}, {80, 24}} {
			w, h := size[0], size[1]
			got := Panel(strings.Repeat("title", 30), strings.Repeat("footer", 30), body, w, h, focused)
			lines := strings.Split(got, "\n")
			if len(lines) != h {
				t.Fatalf("%dx%d focused=%v: %d lines", w, h, focused, len(lines))
			}
			for i, l := range lines {
				if n := ansi.StringWidth(l); n != w {
					t.Fatalf("%dx%d focused=%v: line %d is %d cells", w, h, focused, i, n)
				}
			}
		}
	}
	if Panel("t", "f", "b", 3, 5, true) != "" || Panel("t", "f", "b", 10, 1, true) != "" {
		t.Fatal("a box too small to draw is not empty")
	}
}

// The title is in the top border and the footer in the bottom one.
func TestPanelTitleAndFooter(t *testing.T) {
	t.Parallel()
	lines := strings.Split(ansi.Strip(Panel("runs", "3 of 9", "body", 30, 4, false)), "\n")
	if !strings.HasPrefix(lines[0], "╭─ runs ") || !strings.HasSuffix(lines[3], " 3 of 9 ─╯") {
		t.Fatalf("borders: %q / %q", lines[0], lines[3])
	}
	if !strings.HasPrefix(lines[1], "│body") {
		t.Fatalf("body: %q", lines[1])
	}
}

func TestFitAndRow(t *testing.T) {
	t.Parallel()
	if got := Fit("ab", 5); got != "ab   " {
		t.Fatalf("pad: %q", got)
	}
	if got := Fit("abcdef", 4); got != "abc…" {
		t.Fatalf("cut: %q", got)
	}
	if Fit("ab", 0) != "" || Fit("ab", -1) != "" {
		t.Fatal("a width below 1 is not empty")
	}
	if got := Row("left side", "R", 8); got != "left … R" {
		t.Fatalf("row: %q", got)
	}
	// The right part wins when there is no room for both.
	if got := Row("left", "right", 3); got != "ri…" {
		t.Fatalf("narrow row: %q", got)
	}
}

// The selection background continues after a style reset inside the line.
func TestHighlightKeepsBackgroundAcrossResets(t *testing.T) {
	t.Parallel()
	line := "a" + ansi.ResetStyle + "b"
	got := Highlight(line, 6, true)
	if ansi.StringWidth(got) != 6 {
		t.Fatalf("width %d", ansi.StringWidth(got))
	}
	prefix := got[:strings.Index(got, "a")]
	if prefix == "" || !strings.Contains(got, ansi.ResetStyle+prefix+"b") {
		t.Fatalf("background not re-applied: %q", got)
	}
	if Highlight(line, 6, false) == got {
		t.Fatal("focused and unfocused rows have the same background")
	}
}

func TestOneLine(t *testing.T) {
	t.Parallel()
	if got := OneLine("a\n  b\tc", 10); got != "a b c" {
		t.Fatalf("fold: %q", got)
	}
	if got := OneLine("abcdef", 4); got != "abc…" {
		t.Fatalf("cap: %q", got)
	}
	if OneLine("abc", 0) != "" {
		t.Fatal("a cap below 1 is not empty")
	}
}
