package azure

import "testing"

func TestIsFailedOperationStatus(t *testing.T) {
	t.Parallel()
	for _, st := range []string{"Failed", "failed", "Failure", " FAILURE "} {
		if !isFailedOperationStatus(st) {
			t.Fatalf("want failed: %q", st)
		}
	}
	for _, st := range []string{"Succeeded", "InProgress", "Started", ""} {
		if isFailedOperationStatus(st) {
			t.Fatalf("want not failed: %q", st)
		}
	}
}

func TestFilterFailedOperationEntries(t *testing.T) {
	t.Parallel()
	in := []ClusterOperationLogEntry{
		{Status: "Succeeded", Operation: "a"},
		{Status: "Failed", Operation: "b", Message: "bad"},
	}
	out := filterFailedOperationEntries(in)
	if len(out) != 1 || out[0].Operation != "b" {
		t.Fatalf("got %#v", out)
	}
}
