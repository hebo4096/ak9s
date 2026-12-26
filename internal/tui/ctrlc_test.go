package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hebo4096/ak9s/internal/azure"
	"github.com/hebo4096/ak9s/internal/releases"
)

func ctrlCKey() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'\x03'}}
}

func TestDetailCtrlCBackToList(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	next, cmd := m.Update(ctrlCKey())
	if cmd != nil {
		t.Fatalf("expected no quit cmd, got %T", cmd())
	}
	m2 := next.(Model)
	if m2.state != viewList {
		t.Fatalf("detail ctrl+c should return to list, state=%v", m2.state)
	}
}

func TestDetailSearchCtrlCCancelsInputOnly(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	m.detail.search.inputActive = true
	m.detail.search.input = "partial"

	next, cmd := m.Update(ctrlCKey())
	if cmd != nil {
		t.Fatalf("expected no quit cmd during search input, got %T", cmd())
	}
	m2 := next.(Model)
	if m2.state != viewDetail {
		t.Fatalf("search input ctrl+c should stay on detail, state=%v", m2.state)
	}
	if m2.detail.search.inputActive || m2.detail.search.input != "" {
		t.Fatal("search input should be cancelled")
	}
}

func TestDetailSearchAnyPrefixCtrlCCancels(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		input string
		back  bool
	}{
		{name: "slash_only", input: "", back: false},
		{name: "slash_text", input: "foo", back: false},
		{name: "question_prefix", input: "bar", back: false},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			m := testDetailModel()
			m.detail.search.inputActive = true
			m.detail.search.input = tc.input
			m.detail.search.inputBackward = tc.name == "question_prefix"
			next, cmd := m.Update(ctrlCKey())
			if cmd != nil {
				t.Fatalf("unexpected quit cmd: %T", cmd())
			}
			m2 := next.(Model)
			if m2.state != viewDetail {
				t.Fatalf("should remain on detail, state=%v", m2.state)
			}
			if m2.detail.search.inputActive {
				t.Fatal("expected search cancelled")
			}
		})
	}
}

func TestReleaseDetailSearchCtrlCCancelsInputOnly(t *testing.T) {
	t.Parallel()
	rd := newReleaseDetailView(releases.Release{TagName: "2026-10-25", Name: "release", Body: "hello"})
	m := Model{state: viewReleaseDetail, releaseDetail: &rd, width: 100, height: 40}
	m.releaseDetail.search.inputActive = true
	m.releaseDetail.search.input = "e"

	next, cmd := m.Update(ctrlCKey())
	if cmd != nil {
		t.Fatal("expected no quit cmd")
	}
	m2 := next.(Model)
	if m2.state != viewReleaseDetail {
		t.Fatalf("should stay on release detail, state=%v", m2.state)
	}
	if m2.releaseDetail.search.inputActive {
		t.Fatal("search input should be cancelled")
	}
}

func TestReleaseDetailTabDoesNotLeave(t *testing.T) {
	t.Parallel()
	rd := newReleaseDetailView(releases.Release{TagName: "2026-10-25", Body: "x"})
	m := Model{state: viewReleaseDetail, releaseDetail: &rd, width: 80, height: 24}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m2 := next.(Model)
	if m2.state != viewReleaseDetail {
		t.Fatalf("tab must not leave release detail, state=%v", m2.state)
	}
}

func TestClusterDetailTabNoOp(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m2 := next.(Model)
	if m2.state != viewDetail {
		t.Fatalf("tab must not leave cluster detail, state=%v", m2.state)
	}
}

func TestCommandModeCtrlCRendersListView(t *testing.T) {
	t.Parallel()
	m := Model{
		state:   viewList,
		listTab: tabClusters,
		width:   120,
		height:  40,
		list:    newListView([]azure.Cluster{{Name: "ak9s", ResourceGroup: "rg"}}),
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m2 := next.(Model)
	next, _ = m2.Update(ctrlCKey())
	m3 := next.(Model)
	if m3.state != viewList {
		t.Fatalf("expected list after ctrl+c, got %v", m3.state)
	}
	plain := ansiRegex.ReplaceAllString(m3.View(), "")
	if !strings.Contains(plain, "tab: releases") || strings.Contains(plain, "tab: complete") {
		t.Fatalf("expected cluster list footer in view after cancel, tail: %q", plain[len(plain)-200:])
	}
}

func TestCommandModeCtrlCCancels(t *testing.T) {
	t.Parallel()
	m := Model{state: viewCommand, commandBuf: "/hel", width: 80, height: 24}
	next, cmd := m.Update(ctrlCKey())
	if cmd != nil {
		t.Fatalf("expected no quit cmd in command mode, got %T", cmd())
	}
	m2 := next.(Model)
	if m2.state != viewList || m2.commandBuf != "" {
		t.Fatalf("command ctrl+c should cancel mode, state=%v buf=%q", m2.state, m2.commandBuf)
	}
}

func TestListCtrlCQuits(t *testing.T) {
	t.Parallel()
	m := Model{state: viewList, listTab: tabClusters, width: 80, height: 24}
	_, cmd := m.Update(ctrlCKey())
	if cmd == nil {
		t.Fatal("list ctrl+c should quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected QuitMsg, got %T", cmd())
	}
}

func TestDoubleCtrlCAfterSearchCancelStaysOnDetail(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	m.detail.search.inputActive = true
	m.detail.search.input = "e"
	next, _ := m.Update(ctrlCKey())
	m1 := next.(Model)
	if m1.state != viewDetail || m1.detail.search.inputActive {
		t.Fatal("first ctrl+c should cancel search only")
	}
	next, _ = m1.Update(ctrlCKey())
	m2 := next.(Model)
	if m2.state != viewDetail {
		t.Fatalf("follow-up ctrl+c within grace should stay on detail, state=%v", m2.state)
	}
}

func TestDetailSearchCommittedCtrlCClearsSearch(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	m.detail.search.inputActive = false
	m.detail.search.query = "ak9s"
	m.detail.search.matches = []searchMatch{{line: 0, col: 0}}
	next, cmd := m.Update(ctrlCKey())
	if cmd != nil {
		t.Fatalf("unexpected quit: %T", cmd())
	}
	m2 := next.(Model)
	if m2.state != viewDetail {
		t.Fatalf("ctrl+c with search results should stay on detail, state=%v", m2.state)
	}
	if m2.detail.search.query != "" || searchStatusLine(&m2.detail.search) != "" {
		t.Fatal("ctrl+c should clear committed search status")
	}
}

func TestDetailCtrlCBackToListAfterSearchCleared(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	next, cmd := m.Update(ctrlCKey())
	if cmd != nil {
		t.Fatalf("unexpected quit: %T", cmd())
	}
	m2 := next.(Model)
	if m2.state != viewList {
		t.Fatalf("ctrl+c without search should return to list, state=%v", m2.state)
	}
}
