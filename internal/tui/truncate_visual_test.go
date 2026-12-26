package tui

import (
	"strings"
	"testing"
)

func TestTruncateVisualUnicodeBoxDrawing(t *testing.T) {
	t.Parallel()
	line := statusStyle.Render(strings.Repeat("─", 120))
	got := truncateVisual(line, 80)
	plain := ansiRegex.ReplaceAllString(got, "")
	if strings.Contains(plain, "\uFFFD") || strings.HasSuffix(plain, "?") {
		t.Fatalf("truncated line breaks UTF-8: %q", plain)
	}
	if len([]rune(plain)) > 80 {
		t.Fatalf("visible len %d want <=80", len([]rune(plain)))
	}
}
