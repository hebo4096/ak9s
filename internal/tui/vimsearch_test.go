package tui

import (
	"testing"

	"github.com/hebo4096/ak9s/internal/azure"
)

func TestFindSearchMatchesDetailGeneralSection(t *testing.T) {
	t.Parallel()
	d := newDetailView(azure.Cluster{Name: "ak9s", ResourceGroup: "rg", Location: "japaneast", NetworkPlugin: "azure"})
	lines := d.buildLines(100)
	matches := findSearchMatches(lines, "General")
	if len(matches) == 0 {
		t.Fatalf("expected General in detail lines, sample: %q", lines[0])
	}
}

func TestHighlightPlainMatchesSkipsOutOfRangeCol(t *testing.T) {
	t.Parallel()
	got := highlightPlainMatches("abcd", "xyzzy", []searchMatch{{line: 0, col: 5}}, 5)
	if got == "" {
		t.Fatal("expected line back without panic")
	}
}

func TestFindSearchMatchesCaseInsensitive(t *testing.T) {
	t.Parallel()
	lines := []string{
		"  Name: ak9s",
		"  FQDN: example.COM",
	}
	matches := findSearchMatches(lines, "com")
	if len(matches) != 1 || matches[0].line != 1 {
		t.Fatalf("unexpected matches: %+v", matches)
	}
}
