package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hebo4096/ak9s/internal/azure"
)

func richTestCluster() azure.Cluster {
	cluster := azure.Cluster{
		Name:              "ak9s",
		ResourceGroup:     "rg",
		Location:          "japaneast",
		KubernetesVersion: "1.36.6",
		NetworkPlugin:     "azure",
		PowerState:        "Running",
		SKU:               "Base",
		Tier:              "Free",
		NodePools: []azure.NodePool{{
			Name:   "nodepool1",
			VMSize: "Standard_DS2_v2",
			Count:  3,
			Mode:   "System",
			Type:   "VirtualMachineScaleSets",
		}},
	}
	for i := 0; i < 12; i++ {
		cluster.MaintenanceConfigs = append(cluster.MaintenanceConfigs, azure.MaintenanceConfig{
			Name:  fmt.Sprintf("maint-%d", i),
			Lines: []string{strings.Repeat("Sunday maintenance slot ", 8)},
		})
	}
	return cluster
}

func testClusterDetailModel() Model {
	d := newDetailView(richTestCluster())
	return Model{
		state:         viewDetail,
		detail:        &d,
		width:         120,
		height:        40,
		selectedSub:   "sub-id",
		subscriptions: []azure.Subscription{{ID: "sub-id", Name: "sub"}},
		userInfo:      azure.UserInfo{UPN: "user@live.com", Name: "tester"},
	}
}

func plainView(m Model) string {
	return ansiRegex.ReplaceAllString(m.View(), "")
}

func TestDetailScrollChangesVisibleContent(t *testing.T) {
	t.Parallel()
	d := newDetailView(richTestCluster())
	d.maxLines = 8
	d.scroll = 0
	plain0 := ansiRegex.ReplaceAllString(d.renderWithMaxLines(100, 8), "")
	d.scroll = 25
	budget := 20
	lines := d.buildLines(100)
	d.clampScrollWithBudget(100, lines, budget, &d.search)
	plain1 := ansiRegex.ReplaceAllString(d.renderWithMaxLines(100, pickMaxLogicalLines(lines, d.scroll, 100, budget)), "")
	if plain0 == plain1 {
		t.Fatal("scroll should change visible detail content")
	}
}

func TestModelClusterDetailScrollJAndK(t *testing.T) {
	t.Parallel()
	m := testClusterDetailModel()
	top := plainView(m)
	if !strings.Contains(top, "General") {
		t.Fatalf("expected General at top, got tail: %q", top[len(top)-min(300, len(top)):])
	}
	for range 30 {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
		m = next.(Model)
	}
	scrolled := plainView(m)
	if top == scrolled {
		t.Fatal("j must change cluster detail view")
	}
	if !strings.Contains(scrolled, "[maint-") {
		t.Fatalf("j should reveal lower sections, tail: %q", scrolled[len(scrolled)-min(400, len(scrolled)):])
	}
	for range 30 {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
		m = next.(Model)
	}
	up := plainView(m)
	if !strings.Contains(up, "General") {
		t.Fatal("k should scroll back toward top (General visible)")
	}
}

func TestModelClusterDetailScrollArrows(t *testing.T) {
	t.Parallel()
	m := testClusterDetailModel()
	for range 25 {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		m = next.(Model)
	}
	down := plainView(m)
	for range 25 {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
		m = next.(Model)
	}
	up := plainView(m)
	if down == up {
		t.Fatal("arrow keys must scroll cluster detail")
	}
	if !strings.Contains(up, "General") {
		t.Fatal("arrow up should show top section again")
	}
}
