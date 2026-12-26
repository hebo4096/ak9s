package tui

import (
	"strings"
	"testing"

	"github.com/hebo4096/ak9s/internal/azure"
)

func TestDetailViewShowsAddonsAndMaintenance(t *testing.T) {
	t.Parallel()
	c := azure.Cluster{
		Name: "ak9s",
		Addons: []string{
			"azurepolicy",
		},
		MaintenanceConfigs: []azure.MaintenanceConfig{
			{Name: "default", Lines: []string{"Allowed: Sunday hours 3"}},
		},
	}
	d := newDetailView(c)
	lines := d.buildLines(120)
	plain := strings.Join(lines, "\n")
	if !strings.Contains(plain, "azurepolicy") {
		t.Fatalf("missing addon in detail: %s", plain)
	}
	if !strings.Contains(plain, "Maintenance Configuration") {
		t.Fatal("missing maintenance section")
	}
	if !strings.Contains(plain, "Sunday hours 3") {
		t.Fatal("missing maintenance line")
	}
}
