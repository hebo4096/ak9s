package azure

import (
	"context"
	"os"
	"testing"
)

// Integration test: skipped when Azure credentials are unavailable.
func TestListClustersIntegration(t *testing.T) {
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
	if len(subs) == 0 {
		t.Fatal("no subscriptions")
	}
	clusters, err := client.ListClusters(ctx, subs)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("subscriptions=%d clusters=%d", len(subs), len(clusters))
}
