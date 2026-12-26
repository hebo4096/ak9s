//go:build integration

package azure

import (
	"context"
	"os"
	"testing"
)

func TestListClusterOperationLogsIntegration(t *testing.T) {
	if os.Getenv("AK9S_INTEGRATION") != "1" {
		t.Skip("set AK9S_INTEGRATION=1")
	}
	ctx := context.Background()
	c, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	subs, err := c.ListSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	clusters, err := c.ListClusters(ctx, subs)
	if err != nil || len(clusters) == 0 {
		t.Fatal("no clusters", err)
	}
	cl := clusters[0]
	sub := Subscription{ID: cl.SubscriptionID, Name: cl.SubscriptionName}
	full, err := c.GetCluster(ctx, sub, cl.ResourceGroup, cl.Name)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("resourceID", full.ResourceID)
	ops, err := c.ListClusterOperationLogs(ctx, full.SubscriptionID, full.ResourceGroup, full.Name, full.ResourceID, DefaultActivityLogQueryDays)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("failed operations=%d", len(ops))
	for i, op := range ops {
		if i >= 5 {
			break
		}
		t.Logf("  [%s] %s %s", op.Source, op.Status, op.Operation)
	}
}
