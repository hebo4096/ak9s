package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hebo4096/ak9s/internal/azure"
)

func TestDetailTabCyclesNodePool(t *testing.T) {
	t.Parallel()
	c := richTestCluster()
	c.NodePools = append(c.NodePools, azure.NodePool{
		Name: "userpool",
		Type: "VirtualMachines",
		Mode: "User",
	})
	d := newDetailView(c)
	m := Model{state: viewDetail, detail: &d, width: 120, height: 40}
	first := plainView(m)
	if !strings.Contains(first, "Managed Cluster") || !strings.Contains(first, "General") {
		t.Fatalf("expected managed cluster tab: %s", first)
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = next.(Model)
	second := plainView(m)
	if !strings.Contains(second, "nodepool1") || !strings.Contains(second, "VM Size") {
		t.Fatalf("expected VMSS pool tab content: %s", second)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = next.(Model)
	third := plainView(m)
	if !strings.Contains(third, "userpool") || !strings.Contains(third, "Virtual Machines scale") {
		t.Fatalf("expected VM pool tab content: %s", third)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = next.(Model)
	fourth := plainView(m)
	if !strings.Contains(fourth, "Failed Operation Logs") {
		t.Fatalf("expected failed operation logs tab: %s", fourth)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = next.(Model)
	wrapped := plainView(m)
	if !strings.Contains(wrapped, "General") {
		t.Fatal("tab on last detail tab should wrap to Managed Cluster")
	}
}
