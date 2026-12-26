package tui

import (
	"strings"
	"testing"

	"github.com/hebo4096/ak9s/internal/azure"
)

func TestLoadingStatusTextSubscriptionsFirst(t *testing.T) {
	t.Parallel()
	m := New(nil)
	if !strings.Contains(m.loadingStatusText(), "subscriptions") {
		t.Fatalf("startup load: %q", m.loadingStatusText())
	}
}

func TestLoadingStatusTextClustersAfterSubs(t *testing.T) {
	t.Parallel()
	m := New(nil)
	m.subscriptions = []azure.Subscription{{ID: "s", Name: "n"}}
	m.loading = true
	if !strings.Contains(m.loadingStatusText(), "AKS clusters") {
		t.Fatalf("after subs: %q", m.loadingStatusText())
	}
}
