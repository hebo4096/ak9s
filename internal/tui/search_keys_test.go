package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hebo4096/ak9s/internal/azure"
)

func testDetailModel() Model {
	d := newDetailView(azure.Cluster{Name: "ak9s", ResourceGroup: "rg", Location: "japaneast"})
	return Model{
		state:  viewDetail,
		detail: &d,
		width:  100,
		height: 40,
	}
}

func TestDetailViewRendersSearchPrompt(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	m.height = 40
	m.width = 120
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m2 := next.(Model)
	plain := ansiRegex.ReplaceAllString(m2.View(), "")
	if !strings.Contains(plain, "/") || !strings.Contains(plain, "█") {
		t.Fatalf("expected search prompt in view, got tail: %q", plain[len(plain)-min(120, len(plain)):])
	}
}

func TestDetailSlashStartsSearch_KeyRunes(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m2 := next.(Model)
	if !m2.detail.search.inputActive {
		t.Fatal("expected vim search input after / (KeyRunes)")
	}
}

func TestDetailSearchEnterCommitsMatch(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	m.detail.search.inputActive = true
	m.detail.search.input = "ak9s"

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m2 := next.(Model)
	if m2.detail.search.inputActive {
		t.Fatal("search input should close after enter")
	}
	if m2.detail.search.query != "ak9s" || len(m2.detail.search.matches) == 0 {
		t.Fatalf("expected committed match for ak9s, query=%q matches=%d", m2.detail.search.query, len(m2.detail.search.matches))
	}
}

func TestDetailVimSearchSequenceAk9s(t *testing.T) {
	t.Parallel()
	m := testDetailModel()
	keys := []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune{'/'}},
		{Type: tea.KeyRunes, Runes: []rune{'a'}},
		{Type: tea.KeyRunes, Runes: []rune{'k'}},
		{Type: tea.KeyRunes, Runes: []rune{'9'}},
		{Type: tea.KeyRunes, Runes: []rune{'s'}},
		{Type: tea.KeyEnter},
	}
	for _, k := range keys {
		next, _ := m.Update(k)
		m = next.(Model)
	}
	if m.detail.search.query != "ak9s" || len(m.detail.search.matches) == 0 {
		t.Fatalf("sequence failed: query=%q matches=%d", m.detail.search.query, len(m.detail.search.matches))
	}
	if searchStatusLine(&m.detail.search) == "" {
		t.Fatal("expected visible search status after commit")
	}
}

func asModel(next tea.Model) Model {
	switch m := next.(type) {
	case Model:
		return m
	case *Model:
		return *m
	default:
		panic("unexpected model type")
	}
}

func TestCommandModeAcceptsSpaceKey(t *testing.T) {
	t.Parallel()
	m := Model{state: viewCommand, commandBuf: "/delete", width: 80, height: 24}
	m = asModel(mustUpdate(m, tea.KeyMsg{Type: tea.KeySpace}))
	if m.commandBuf != "/delete " {
		t.Fatalf("KeySpace: buf=%q", m.commandBuf)
	}
	for _, r := range "ak9s/ak9s" {
		m = asModel(mustUpdate(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}))
	}
	want := "/delete ak9s/ak9s"
	if m.commandBuf != want {
		t.Fatalf("command buf=%q want %q", m.commandBuf, want)
	}
}

func mustUpdate(m Model, msg tea.KeyMsg) tea.Model {
	next, _ := m.Update(msg)
	return next
}

func TestListSlashOpensCommandMode(t *testing.T) {
	t.Parallel()
	m := Model{state: viewList, listTab: tabClusters, width: 80, height: 24}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m2 := next.(Model)
	if m2.state != viewCommand || m2.commandBuf != "/" {
		t.Fatalf("list / should open command mode, state=%v buf=%q", m2.state, m2.commandBuf)
	}
}
