package tui

import (
	"fmt"
	"strings"

	"github.com/hebo4096/ak9s/internal/azure"
)

type versionTabData struct {
	locationKey string
	catalog     azure.RegionKubernetesVersions
}

type availableVersionsView struct {
	scroll int
	data   versionTabData
}

func (v *availableVersionsView) up() {
	if v.scroll > 0 {
		v.scroll--
	}
}

func (v *availableVersionsView) down() {
	v.scroll++
}

func (v *availableVersionsView) render(width int) string {
	if width <= 0 {
		width = 120
	}
	cat := v.data.catalog
	var lines []string
	lines = append(lines, sectionStyle.Render("AKS Kubernetes versions"))
	lines = append(lines, renderField("  Location", cat.Location))
	lines = append(lines, helpStyle.Render("  Region catalog (az aks get-versions). Patches listed per minor release."))
	lines = append(lines, "")

	lines = append(lines, headerStyle.Render("  Kubernetes Official"))
	lines = append(lines, renderMinorGroups(width, cat.KubernetesOfficial)...)
	lines = append(lines, "")
	lines = append(lines, headerStyle.Render("  Long Term Support (AKS LTS)"))
	lines = append(lines, renderMinorGroups(width, cat.LongTermSupport)...)

	if len(cat.KubernetesOfficial) == 0 && len(cat.LongTermSupport) == 0 {
		lines = append(lines, statusStyle.Render("  No versions returned for this location."))
	}

	lines = append(lines, "")
	lines = append(lines, helpStyle.Render("/ : change region · r: refresh · ↑/↓: scroll · "+helpSwitchTab))

	body := strings.Join(lines, "\n")
	maxVisual := max(22, 28)
	return scrollVisualWindow(body, width, maxVisual, v.scroll)
}

func renderMinorGroups(width int, groups []azure.K8sMinorVersionGroup) []string {
	if len(groups) == 0 {
		return []string{statusStyle.Render("    —")}
	}
	const minorCol = 8
	var out []string
	for _, g := range groups {
		minor := g.Minor
		if g.IsPreview {
			minor += " (preview)"
		}
		patchText := strings.Join(g.Patches, "  ")
		line := fmt.Sprintf("    %-*s | %s", minorCol, minor, patchText)
		out = append(out, valueStyle.Render(truncateVisual(line, width)))
	}
	return out
}

// scrollVisualWindow returns a slice of visual lines from a scroll offset.
func scrollVisualWindow(body string, width, maxVisual, startVisual int) string {
	raw := strings.Split(body, "\n")
	var visual []string
	for _, line := range raw {
		stripped := ansiRegex.ReplaceAllString(line, "")
		runes := []rune(stripped)
		if len(runes) == 0 {
			visual = append(visual, line)
			continue
		}
		for i := 0; i < len(runes); i += width {
			end := i + width
			if end > len(runes) {
				end = len(runes)
			}
			if i == 0 {
				visual = append(visual, line)
			} else {
				visual = append(visual, string(runes[i:end]))
			}
		}
	}
	if startVisual >= len(visual) {
		startVisual = len(visual) - 1
	}
	if startVisual < 0 {
		startVisual = 0
	}
	end := startVisual + maxVisual
	if end > len(visual) {
		end = len(visual)
	}
	return strings.Join(visual[startVisual:end], "\n")
}
