//go:build integration

package tui

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/hebo4096/ak9s/internal/azure"
)

func TestFailedOperationLogsLiveCluster(t *testing.T) {
	if os.Getenv("AK9S_INTEGRATION") != "1" {
		t.Skip("set AK9S_INTEGRATION=1")
	}
	ctx := context.Background()
	c, err := azure.NewClient()
	if err != nil {
		t.Fatal(err)
	}
	subs, err := c.ListSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	clusters, err := c.ListClusters(ctx, subs)
	if err != nil {
		t.Fatal(err)
	}
	var target *azure.Cluster
	for i := range clusters {
		if clusters[i].Name == "faildemo" {
			target = &clusters[i]
			break
		}
	}
	if target == nil {
		t.Skip("faildemo cluster not present (run verification create first)")
	}
	sub := azure.Subscription{ID: target.SubscriptionID, Name: target.SubscriptionName}
	full, err := c.GetCluster(ctx, sub, target.ResourceGroup, target.Name)
	if err != nil {
		t.Fatal(err)
	}
	ops, err := c.ListClusterOperationLogs(ctx, full.SubscriptionID, full.ResourceGroup, full.Name, full.ResourceID, azure.DefaultActivityLogQueryDays)
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) == 0 {
		t.Fatal("expected at least one failed operation on faildemo")
	}
	d := newDetailView(full)
	d.tab = d.operationsTabIndex()
	d.opsFetched = true
	d.opsEntries = ops
	plain := ansiRegex.ReplaceAllString(strings.Join(d.buildOperationLogsLines(120), "\n"), "")
	if !strings.Contains(plain, "Recent Failed Operation Logs") {
		t.Fatalf("missing section title: %s", plain)
	}
	if !strings.Contains(plain, "Failed") || !strings.Contains(plain, ops[0].Operation) {
		t.Fatalf("missing failed entry: %s", plain)
	}
	if ops[0].Message != "" && !strings.Contains(plain, "K8sVersionNotSupported") && len(ops[0].Message) > 20 {
		msgSnippet := ops[0].Message
		if len(msgSnippet) > 30 {
			msgSnippet = msgSnippet[:30]
		}
		if !strings.Contains(plain, strings.TrimSpace(msgSnippet[:min(20, len(msgSnippet))])) {
			t.Logf("full message: %q", ops[0].Message)
			t.Fatalf("error message may be truncated in UI: %s", plain)
		}
	}
	t.Log(plain)
}
