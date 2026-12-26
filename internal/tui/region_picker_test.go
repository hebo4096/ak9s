package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hebo4096/ak9s/internal/azure"
)

func TestRegionPickerTabSwitchesListTab(t *testing.T) {
	t.Parallel()
	m := Model{
		state:        viewList,
		listTab:      tabAvailableVersions,
		width:        80,
		selectedSub:  "sub1",
		regionPicker: regionPicker{active: true, filter: "east"},
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m2 := next.(Model)
	if m2.listTab != tabClusters {
		t.Fatalf("listTab=%v want clusters", m2.listTab)
	}
	if m2.regionPicker.active {
		t.Fatal("picker should close when switching list tab")
	}
}

func TestVersionsTabOpensRegionPicker(t *testing.T) {
	t.Parallel()
	m := Model{
		state:       viewList,
		listTab:     tabReleases,
		width:       100,
		height:      30,
		selectedSub: "sub1",
	}
	next, _ := m.toggleListTab()
	m2 := next.(Model)
	if m2.listTab != tabAvailableVersions {
		t.Fatalf("tab=%v", m2.listTab)
	}
	if !m2.regionPicker.active {
		t.Fatal("expected region picker open when entering Available Version tab")
	}
}

func TestVersionsSlashOpensRegionPicker(t *testing.T) {
	t.Parallel()
	m := Model{
		state:       viewList,
		listTab:     tabAvailableVersions,
		width:       100,
		height:      30,
		selectedSub: "sub1",
		list: newListView([]azure.Cluster{
			{Name: "a", Location: "japaneast", SubscriptionID: "sub1"},
		}),
		versionsLocation: "japaneast",
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m2 := next.(Model)
	if !m2.regionPicker.active {
		t.Fatal("expected region picker open on / in Available Version tab")
	}
}

func TestRegionPickerPrefixMatchEast(t *testing.T) {
	t.Parallel()
	m := Model{width: 80}
	candidates := m.regionPickerCandidates()
	var p regionPicker
	p.filter = "east"
	filtered := p.filtered(candidates)
	wantSub := map[string]bool{"eastus": true, "eastasia": true, "eastus2": true}
	for _, name := range filtered {
		if !wantSub[name] && !strings.HasPrefix(name, "east") {
			t.Fatalf("unexpected match %q for prefix east", name)
		}
	}
	for key := range wantSub {
		if !containsStr(filtered, key) {
			t.Fatalf("missing %q in %#v", key, filtered)
		}
	}
	if containsStr(filtered, "japaneast") {
		t.Fatal("japaneast should not prefix-match east")
	}
}

func containsStr(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

func TestRegionPickerFilterAndCommit(t *testing.T) {
	t.Parallel()
	var p regionPicker
	candidates := []string{"eastus", "japaneast", "westeurope"}
	p.begin("japaneast", candidates)
	p.filter = "japan"
	filtered := p.filtered(candidates)
	if len(filtered) != 1 || filtered[0] != "japaneast" {
		t.Fatalf("filter: %#v", filtered)
	}
	if loc := p.commitLocation(candidates); loc != "japaneast" {
		t.Fatalf("commit=%q", loc)
	}
	p.filter = "brazilsouth"
	if loc := p.commitLocation(candidates); loc != "brazilsouth" {
		t.Fatalf("custom commit=%q", loc)
	}
}

func TestRegionPickerJKTypedAsFilter(t *testing.T) {
	t.Parallel()
	m := Model{
		state:        viewList,
		listTab:      tabAvailableVersions,
		width:        80,
		selectedSub:  "sub",
		regionPicker: regionPicker{active: true},
	}
	m, _ = m.handleRegionPickerKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	m, _ = m.handleRegionPickerKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	m, _ = m.handleRegionPickerKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	if m.regionPicker.filter != "jap" {
		t.Fatalf("filter=%q want jap", m.regionPicker.filter)
	}
}

func TestRegionPickerEnterSetsVersionsLocation(t *testing.T) {
	t.Parallel()
	m := Model{
		state:        viewList,
		listTab:      tabAvailableVersions,
		width:        80,
		selectedSub:  "sub-default",
		regionPicker: regionPicker{active: true, cursor: 0, filter: "japaneast"},
	}
	m2, cmd := m.handleRegionPickerKey(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.EqualFold(m2.versionsLocation, "japaneast") {
		t.Fatalf("versionsLocation=%q", m2.versionsLocation)
	}
	if m2.versionsSub != "sub-default" {
		t.Fatalf("versionsSub=%q", m2.versionsSub)
	}
	if m2.regionPicker.active {
		t.Fatal("picker should close after enter")
	}
	if cmd == nil {
		t.Fatal("expected load command")
	}
}
