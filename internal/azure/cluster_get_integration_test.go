package azure

import (
	"context"
	"os"
	"strings"
	"testing"
)

// TestGetClusterAk9sIntegration loads ak9s/ak9s for manual verification of addons & maintenance display.
func TestGetClusterAk9sIntegration(t *testing.T) {
	if os.Getenv("AK9S_INTEGRATION") == "" {
		t.Skip("set AK9S_INTEGRATION=1 to run")
	}
	ctx := context.Background()
	client, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	subs, err := client.ListSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var sub Subscription
	for _, s := range subs {
		if strings.EqualFold(s.Name, "Visual Studio Enterprise サブスクリプション") || s.ID != "" {
			sub = s
			break
		}
	}
	if sub.ID == "" && len(subs) > 0 {
		sub = subs[0]
	}
	cluster, err := client.GetCluster(ctx, sub, "ak9s", "ak9s")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("addons (%d): %v", len(cluster.Addons), cluster.Addons)
	t.Logf("maintenance (%d)", len(cluster.MaintenanceConfigs))
	for _, mc := range cluster.MaintenanceConfigs {
		t.Logf("  [%s] %v", mc.Name, mc.Lines)
	}
}
