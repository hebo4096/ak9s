package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hebo4096/ak9s/internal/azure"
	"github.com/hebo4096/ak9s/internal/releases"
)

func longReleaseBody() string {
	var b strings.Builder
	for i := 0; i < 80; i++ {
		b.WriteString("  - item with a long wrapped URL https://example.com/azure/aks/path/segment/")
		b.WriteString(strings.Repeat("x", 40))
		b.WriteString("\n")
	}
	return b.String()
}

func testReleaseDetailModel() Model {
	rd := newReleaseDetailView(releases.Release{
		TagName:     "2024-10-25",
		Name:        "Release 2024-10-25",
		PublishedAt: time.Date(2024, 10, 27, 23, 42, 0, 0, time.UTC),
		HTMLURL:     "https://github.com/Azure/AKS/releases/tag/2024-10-25",
		Body:        longReleaseBody(),
	})
	return Model{
		state:         viewReleaseDetail,
		releaseDetail: &rd,
		width:         120,
		height:        40,
		subscriptions: []azure.Subscription{{ID: "sub", Name: "sub"}},
		userInfo:      azure.UserInfo{UPN: "u@live.com", Name: "tester"},
		selectedSub:   "sub",
	}
}

func TestReleaseDetailPinnedMetaStableOnScroll(t *testing.T) {
	t.Parallel()
	m := testReleaseDetailModel()
	w := m.terminalWidth()
	header := ansiRegex.ReplaceAllString(m.renderHeader(), "")
	meta := ansiRegex.ReplaceAllString(m.releaseDetail.metaBlock(w), "")

	before := ansiRegex.ReplaceAllString(m.View(), "")
	if !strings.Contains(before, meta) {
		t.Fatal("expected pinned release meta in view")
	}
	prefix := header + meta
	for range 40 {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = next.(Model)
	}
	after := ansiRegex.ReplaceAllString(m.View(), "")
	if !strings.HasPrefix(after, prefix) {
		t.Fatal("logo/azure env and Release meta must stay fixed while scrolling notes")
	}
	if before == after {
		t.Fatal("j must scroll release notes content")
	}
}

func TestReleaseDetailSearchCommitViewNoPanic(t *testing.T) {
	t.Parallel()
	m := testReleaseDetailModel()
	m.releaseDetail.search.inputActive = true
	m.releaseDetail.search.input = "item"
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("View panicked after release search commit: %v", r)
		}
	}()
	_ = m.View()
	if m.releaseDetail.search.query == "" || len(m.releaseDetail.search.matches) == 0 {
		t.Fatal("expected search to commit with matches in release body")
	}
}

func TestReleaseDetailViewHeightStable(t *testing.T) {
	t.Parallel()
	m := testReleaseDetailModel()
	h := m.height
	var prevLines int
	for step := 0; step < 30; step++ {
		plain := ansiRegex.ReplaceAllString(m.View(), "")
		n := countVisualLines(plain, m.width)
		if n > h+2 {
			t.Fatalf("view height %d exceeds terminal %d at scroll step %d", n, h, step)
		}
		if prevLines > 0 && (n > prevLines+1 || n < prevLines-1) {
			t.Fatalf("viewport jumped %d -> %d at step %d (header jitter)", prevLines, n, step)
		}
		prevLines = n
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = next.(Model)
	}
}
