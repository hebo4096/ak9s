package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/hebo4096/ak9s/internal/azure"
)

func TestFailedOperationLogsTabPromptsLoadBeforeFetch(t *testing.T) {
	t.Parallel()
	d := newDetailView(azure.Cluster{Name: "c", ResourceGroup: "rg"})
	d.tab = d.operationsTabIndex()
	plain := strings.Join(d.buildOperationLogsLines(100), "\n")
	if !strings.Contains(plain, "Press r to load") {
		t.Fatalf("expected load prompt: %s", plain)
	}
}

func TestFailedOperationLogsTabRendersRetentionHint(t *testing.T) {
	t.Parallel()
	d := newDetailView(azure.Cluster{Name: "c", ResourceGroup: "rg"})
	d.tab = d.operationsTabIndex()
	d.opsFetched = true
	d.opsEntries = []azure.ClusterOperationLogEntry{{
		Time:      time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Source:    "AKS",
		Operation: "upgrade",
		Status:    "Failed",
		Message:   "short",
	}}
	plain := strings.Join(d.buildOperationLogsLines(100), "\n")
	if !strings.Contains(plain, "Recent Failed Operation Logs") || !strings.Contains(plain, "upgrade") {
		t.Fatalf("unexpected operation logs render: %s", plain)
	}
	if strings.Contains(plain, "Succeeded") {
		t.Fatal("should not show succeeded entries")
	}
}

func TestFailedOperationMessageWrapsWithoutEllipsis(t *testing.T) {
	t.Parallel()
	longMsg := strings.Repeat("x", 200)
	d := newDetailView(azure.Cluster{Name: "c", ResourceGroup: "rg"})
	d.opsFetched = true
	d.opsEntries = []azure.ClusterOperationLogEntry{{
		Time:      time.Now().UTC(),
		Source:    "AKS",
		Operation: "create",
		Status:    "Failed",
		Message:   longMsg,
	}}
	width := 80
	plain := strings.Join(d.buildOperationLogsLines(width), "\n")
	if strings.Count(plain, "x") != len(longMsg) {
		t.Fatalf("expected full message runes in output; count=%d want %d", strings.Count(plain, "x"), len(longMsg))
	}
	plainVisible := ansiRegex.ReplaceAllString(plain, "")
	if strings.Contains(plainVisible, "...") {
		t.Fatalf("message should not be truncated: %q", plainVisible)
	}
}
