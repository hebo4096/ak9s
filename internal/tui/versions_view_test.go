package tui

import (
	"strings"
	"testing"

	"github.com/hebo4096/ak9s/internal/azure"
)

func TestAvailableVersionsRenderSupportPlanSections(t *testing.T) {
	t.Parallel()
	v := availableVersionsView{
		data: versionTabData{
			locationKey: "japaneast",
			catalog: azure.RegionKubernetesVersions{
				Location: "japaneast",
				KubernetesOfficial: []azure.K8sMinorVersionGroup{{
					Minor:   "1.37",
					Patches: []string{"1.37.0", "1.37.1", "1.37.2"},
				}},
				LongTermSupport: []azure.K8sMinorVersionGroup{{
					Minor:   "1.31",
					Patches: []string{"1.31.100"},
				}},
			},
		},
	}
	plain := ansiRegex.ReplaceAllString(v.render(120), "")
	if !strings.Contains(plain, "Kubernetes Official") || !strings.Contains(plain, "Long Term Support") {
		t.Fatalf("missing plan sections: %s", plain)
	}
	if !strings.Contains(plain, "1.37") || !strings.Contains(plain, "|") || !strings.Contains(plain, "1.37.1") {
		t.Fatalf("expected grouped minor line: %s", plain)
	}
	if strings.Contains(plain, "1.37.1.37") {
		t.Fatal("doubled minor prefix should not appear")
	}
}
