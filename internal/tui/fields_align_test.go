package tui

import (
	"strings"
	"testing"
)

func TestRenderFieldValueColumnAlign(t *testing.T) {
	t.Parallel()
	lines := []struct {
		label string
		value string
	}{
		{"  Name", "ak9s"},
		{"  Node OS Upgrade Channel", "NodeImage"},
		{"    Node Image Version", "AKSUbuntu-2404"},
		{"    Cluster Autoscaler", "disabled"},
	}
	for _, tc := range lines {
		line := renderField(tc.label, tc.value)
		plain := ansiRegex.ReplaceAllString(line, "")
		idx := strings.Index(plain, tc.value)
		if idx != clusterDetailValueColumn {
			t.Fatalf("%q: value at %d, want %d; line=%q", tc.label, idx, clusterDetailValueColumn, plain)
		}
	}
}
