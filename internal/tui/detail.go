package tui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hebo4096/ak9s/internal/azure"
)

type detailView struct {
	cluster       azure.Cluster
	tab           int
	scroll        int
	maxLines      int
	loadingDetail bool
	detailErr     string
	opsLoading    bool
	opsFetched    bool
	opsErr        string
	opsEntries    []azure.ClusterOperationLogEntry
	search        vimSearcher
}

func newDetailView(cluster azure.Cluster) detailView {
	return detailView{
		cluster:  cluster,
		maxLines: 30,
		scroll:   0,
	}
}

func (d *detailView) up() {
	if d.scroll > 0 {
		d.scroll--
	}
}

func (d *detailView) down() {
	d.scroll++
}

func (d *detailView) renderWithMaxLines(width, maxLines int) string {
	lines := d.buildLines(width)
	return renderScrollable(lines, d.scroll, maxLines, width, &d.search, 0)
}

func (d *detailView) buildLines(width int) []string {
	d.clampTab()
	if d.tab == detailTabManaged {
		return d.buildManagedClusterLines(width)
	}
	if d.isOperationsTab() {
		return d.buildOperationLogsLines(width)
	}
	idx := d.tab - 1
	if idx < 0 || idx >= len(d.cluster.NodePools) {
		return []string{statusStyle.Render("  No node pool for this tab")}
	}
	return d.buildNodePoolLines(width, d.cluster.NodePools[idx])
}

func (d *detailView) buildOperationLogsLines(width int) []string {
	var lines []string
	lines = append(lines, sectionStyle.Render("  Recent Failed Operation Logs"))
	lines = append(lines, helpStyle.Render("  Failed AKS async operations and Activity Log events for this cluster."))
	lines = append(lines, helpStyle.Render(fmt.Sprintf(
		"  Activity log retention (platform default %d days; AK9S queries last %d days).",
		azure.ActivityLogRetentionDays,
		azure.DefaultActivityLogQueryDays,
	)))
	lines = append(lines, "")

	if d.opsLoading {
		lines = append(lines, statusStyle.Render("  Loading failed operation history from Azure..."))
	} else if d.opsErr != "" {
		lines = append(lines, stoppedStyle.Render("  "+d.opsErr))
	} else if !d.opsFetched {
		lines = append(lines, statusStyle.Render("  Press r to load failed operations from Azure."))
	} else if len(d.opsEntries) == 0 {
		lines = append(lines, statusStyle.Render("  No failed operations in the queried window."))
	} else {
		for _, e := range d.opsEntries {
			appendFailedOperationEntry(&lines, width, e)
			lines = append(lines, "")
		}
	}

	rHelp := "r: load logs"
	if d.opsFetched {
		rHelp = "r: refresh logs"
	}
	lines = append(lines, helpStyle.Render(helpSwitchTab+" | "+rHelp+" | ↑/↓: scroll | esc: back"))
	return lines
}

func appendFailedOperationEntry(lines *[]string, width int, e azure.ClusterOperationLogEntry) {
	ts := e.Time.UTC().Format(time.RFC3339)
	if e.EndTime != nil && !e.EndTime.IsZero() {
		ts += " → " + e.EndTime.UTC().Format(time.RFC3339)
	}
	*lines = append(*lines, headerStyle.Render(fmt.Sprintf("  [%s] %s", e.Source, ts)))
	*lines = append(*lines, renderFieldRaw("    Status", stoppedStyle.Render(e.Status)))
	*lines = appendWrappedDetailValue(*lines, "    Operation", e.Operation, width)
	if e.Caller != "" {
		*lines = appendWrappedDetailValue(*lines, "    Caller", e.Caller, width)
	}
	if e.Message != "" {
		*lines = appendWrappedDetailValueRaw(*lines, "    Message", e.Message, width, renderStoppedStyle)
	}
}

func renderStoppedStyle(s string) string { return stoppedStyle.Render(s) }
func renderValueStyle(s string) string   { return valueStyle.Render(s) }

func appendWrappedDetailValue(lines []string, label, value string, width int) []string {
	return appendWrappedDetailValueRaw(lines, label, value, width, renderValueStyle)
}

func appendWrappedDetailValueRaw(lines []string, label, value string, width int, style func(string) string) []string {
	if value == "" {
		return lines
	}
	maxLen := width - clusterDetailValueColumn
	if maxLen < 24 {
		maxLen = 48
	}
	runes := []rune(value)
	blank := labelStyle.Render(strings.Repeat(" ", clusterDetailValueColumn))
	for i := 0; i < len(runes); i += maxLen {
		end := i + maxLen
		if end > len(runes) {
			end = len(runes)
		}
		chunk := string(runes[i:end])
		if i == 0 {
			lines = append(lines, labelStyle.Render(padLabelToValueColumn(label))+style(chunk))
		} else {
			lines = append(lines, blank+style(chunk))
		}
	}
	return lines
}

func (d *detailView) buildManagedClusterLines(width int) []string {
	var lines []string
	c := d.cluster

	// General info
	lines = append(lines, sectionStyle.Render("  General"))
	lines = append(lines, renderField("  Name", c.Name))
	lines = append(lines, renderField("  Resource Group", c.ResourceGroup))
	lines = append(lines, renderField("  Resource URI", c.ResourceID))
	lines = append(lines, renderField("  Subscription", fmt.Sprintf("%s (%s)", c.SubscriptionName, c.SubscriptionID)))
	lines = append(lines, renderField("  Location", c.Location))
	lines = append(lines, renderField("  Kubernetes Version", c.KubernetesVersion))

	state := c.ProvisioningState
	if state != "" && state != "Succeeded" {
		lines = append(lines, renderFieldRaw("  Provisioning State", stoppedStyle.Render(state)))
		if c.ProvisioningError != "" {
			errText := c.ProvisioningError
			// Wrap error message to fit within terminal width
			labelWidth := clusterDetailValueColumn
			maxLen := width - labelWidth
			if maxLen < 20 {
				maxLen = 60
			}
			for i := 0; i < len(errText); i += maxLen {
				end := i + maxLen
				if end > len(errText) {
					end = len(errText)
				}
				chunk := errText[i:end]
				if i == 0 {
					lines = append(lines, renderFieldRaw("  Operation Error", stoppedStyle.Render(chunk)))
				} else {
					lines = append(lines, "                      "+stoppedStyle.Render(chunk))
				}
			}
		} else {
			lines = append(lines, renderFieldRaw("  Error", statusStyle.Render("(loading...)")))
		}
	} else {
		lines = append(lines, renderField("  Provisioning State", state))
	}

	powerLine := c.PowerState
	if c.PowerState == "Running" {
		powerLine = runningStyle.Render(c.PowerState)
	} else if c.PowerState != "" {
		powerLine = stoppedStyle.Render(c.PowerState)
	}
	lines = append(lines, renderFieldRaw("  Power State", powerLine))

	lines = append(lines, renderField("  FQDN", c.FQDN))
	lines = append(lines, renderField("  Total Nodes", fmt.Sprintf("%d", c.NodeCount)))
	lines = append(lines, renderField("  SKU / Tier", fmt.Sprintf("%s / %s", c.SKU, c.Tier)))
	if c.SupportPlan != "" {
		lines = append(lines, renderField("  Support Plan", c.SupportPlan))
	}
	if c.OutboundType != "" {
		lines = append(lines, renderField("  Outbound Type", c.OutboundType))
	}
	lines = append(lines, "")

	lines = append(lines, sectionStyle.Render("  Upgrades & Autoscaling"))
	upgradeChannel := c.UpgradeChannel
	if upgradeChannel == "" {
		upgradeChannel = "none"
	}
	nodeOSChannel := c.NodeOSUpgradeChannel
	if nodeOSChannel == "" {
		nodeOSChannel = "none"
	}
	lines = append(lines, renderField("  Upgrade Channel", upgradeChannel))
	lines = append(lines, renderField("  Node OS Upgrade Channel", nodeOSChannel))

	nap := "disabled (Manual)"
	if c.NodeProvisioningMode != "" {
		if c.NodeProvisioningMode == "Auto" {
			nap = "enabled (Auto / NAP)"
		} else {
			nap = c.NodeProvisioningMode
		}
	}
	lines = append(lines, renderField("  Node Auto Provisioning", nap))

	ca := "disabled"
	if c.ClusterAutoscalerEnabled {
		ca = "enabled (at least one pool)"
	}
	lines = append(lines, renderField("  Cluster Autoscaler", ca))
	lines = append(lines, "")

	if len(c.MaintenanceConfigs) > 0 {
		lines = append(lines, sectionStyle.Render("  Maintenance Configuration"))
		for _, mc := range c.MaintenanceConfigs {
			lines = append(lines, headerStyle.Render("    ["+mc.Name+"]"))
			for _, ln := range mc.Lines {
				lines = append(lines, statusStyle.Render("      "+ln))
			}
		}
		lines = append(lines, "")
	}

	// Network
	lines = append(lines, sectionStyle.Render("  Network"))
	lines = append(lines, renderField("  Network Plugin", c.NetworkPlugin))
	networkPolicy := c.NetworkPolicy
	if networkPolicy == "" {
		networkPolicy = "none"
	}
	lines = append(lines, renderField("  Network Policy", networkPolicy))
	networkDataplane := c.NetworkDataplane
	if networkDataplane == "" {
		networkDataplane = "none"
	}
	lines = append(lines, renderField("  Network Dataplane", networkDataplane))
	lines = append(lines, renderField("  Service CIDR", c.ServiceCIDR))
	lines = append(lines, renderField("  DNS Service IP", c.DNSServiceIP))
	lines = append(lines, renderField("  Pod CIDR", c.PodCIDR))
	lines = append(lines, "")
	if len(c.NodePools) > 0 {
		lines = append(lines, sectionStyle.Render("  Node Pools (summary)"))
		for _, np := range c.NodePools {
			lines = append(lines, statusStyle.Render(fmt.Sprintf("    • %s — %s, %s, count %d (tab → pool detail)",
				np.Name, nodePoolTypeLabel(np), np.Mode, np.Count)))
		}
		lines = append(lines, "")
	}

	// Tags
	if len(c.Tags) > 0 {
		lines = append(lines, "")
		lines = append(lines, sectionStyle.Render("  Tags"))
		for k, v := range c.Tags {
			lines = append(lines, renderField("    "+k, v))
		}
	}

	// Addons
	lines = append(lines, "")
	lines = append(lines, sectionStyle.Render("  Addons"))
	if len(c.Addons) > 0 {
		for _, addon := range c.Addons {
			lines = append(lines, valueStyle.Render("    • "+addon))
		}
	} else {
		lines = append(lines, statusStyle.Render("    No addons enabled"))
	}

	// Extensions
	lines = append(lines, "")
	lines = append(lines, sectionStyle.Render("  Extensions"))
	if len(c.Extensions) > 0 {
		for _, ext := range c.Extensions {
			lines = append(lines, valueStyle.Render("    • "+ext))
		}
	} else {
		lines = append(lines, statusStyle.Render("    No extensions installed"))
	}

	lines = append(lines, "")
	status := helpSwitchTab + " | esc/ctrl+c: back | / ?: search | n N: next/prev | r: refresh | ↑/↓: scroll | q: quit"
	if d.loadingDetail {
		status = statusStyle.Render("  Reloading from Azure...") + "\n" + helpStyle.Render(status)
	} else if d.detailErr != "" {
		status = stoppedStyle.Render("  "+d.detailErr) + "\n" + helpStyle.Render(status)
	} else {
		status = helpStyle.Render(status)
	}
	lines = append(lines, status)
	return lines
}

func (d *detailView) buildNodePoolLines(width int, np azure.NodePool) []string {
	var lines []string
	lines = append(lines, sectionStyle.Render(fmt.Sprintf("  Node Pool — %s", np.Name)))
	lines = append(lines, renderField("  Type", nodePoolTypeLabel(np)))
	lines = append(lines, renderField("  Mode", np.Mode))
	if np.ProvisioningState != "" {
		lines = append(lines, renderField("  Provisioning State", np.ProvisioningState))
	}
	powerLine := np.PowerState
	if np.PowerState == "Running" {
		powerLine = runningStyle.Render(np.PowerState)
	} else if np.PowerState != "" {
		powerLine = stoppedStyle.Render(np.PowerState)
	}
	lines = append(lines, renderFieldRaw("  Power State", powerLine))
	lines = append(lines, renderField("  K8s Version", np.K8sVersion))
	if np.NodeImageVersion != "" {
		lines = append(lines, renderField("  Node Image Version", np.NodeImageVersion))
	}
	if np.Upgrade.LatestNodeImageVersion != "" && np.Upgrade.LatestNodeImageVersion != np.NodeImageVersion {
		lines = append(lines, renderField("  Latest Node Image", np.Upgrade.LatestNodeImageVersion))
	}
	if len(np.Upgrade.KubernetesUpgrades) > 0 {
		lines = append(lines, renderField("  K8s Upgrades", strings.Join(np.Upgrade.KubernetesUpgrades, ", ")))
	}
	lines = append(lines, "")

	switch np.Type {
	case "VirtualMachines":
		lines = append(lines, sectionStyle.Render("  Virtual Machines scale"))
		if len(np.ManualVMCounts) > 0 {
			lines = append(lines, headerStyle.Render("    Declared (virtualMachinesProfile.scale.manual)"))
			for _, m := range np.ManualVMCounts {
				lines = append(lines, renderField("    Size", fmt.Sprintf("%s × %d", m.Size, m.Count)))
			}
		} else {
			lines = append(lines, statusStyle.Render("    No manual VM scale declared"))
		}
		lines = append(lines, "")
		if len(np.StatusVMCounts) > 0 {
			lines = append(lines, headerStyle.Render("    Observed (virtualMachineNodesStatus)"))
			for _, m := range np.StatusVMCounts {
				lines = append(lines, renderField("    Size", fmt.Sprintf("%s × %d", m.Size, m.Count)))
			}
		} else {
			lines = append(lines, statusStyle.Render("    No VM node status reported yet"))
		}
	default:
		lines = append(lines, sectionStyle.Render("  Virtual Machine Scale Set"))
		lines = append(lines, renderField("  VM Size", np.VMSize))
		lines = append(lines, renderField("  Count", fmt.Sprintf("%d (min: %d, max: %d)", np.Count, np.MinCount, np.MaxCount)))
		if np.OSSKU != "" {
			lines = append(lines, renderField("  OS SKU", np.OSSKU))
		}
		if np.OSDiskType != "" {
			lines = append(lines, renderField("  OS Disk Type", np.OSDiskType))
		}
		lines = append(lines, renderField("  OS Type", np.OSType))
		if np.OSDiskSizeGB > 0 {
			lines = append(lines, renderField("  OS Disk Size", fmt.Sprintf("%d GB", np.OSDiskSizeGB)))
		}
		if np.MaxPods > 0 {
			lines = append(lines, renderField("  Max Pods", fmt.Sprintf("%d", np.MaxPods)))
		}
		if len(np.AvailabilityZones) > 0 {
			lines = append(lines, renderField("  Availability Zones", strings.Join(np.AvailabilityZones, ", ")))
		}
		autoscale := "disabled"
		if np.EnableAutoScaling {
			autoscale = "enabled"
		}
		lines = append(lines, renderField("  Cluster Autoscaler", autoscale))
		if np.ScaleSetPriority != "" {
			lines = append(lines, renderField("  Scale Set Priority", np.ScaleSetPriority))
		}
		if np.SpotMaxPrice != "" {
			lines = append(lines, renderField("  Spot Max Price", np.SpotMaxPrice))
		}
		if np.ScaleDownMode != "" {
			lines = append(lines, renderField("  Scale Down Mode", np.ScaleDownMode))
		}
		if np.MaxSurge != "" {
			lines = append(lines, renderField("  Upgrade Max Surge", np.MaxSurge))
		}
	}

	lines = append(lines, "")
	lines = append(lines, sectionStyle.Render("  Network"))
	vnetSubnet := np.VnetSubnet
	if vnetSubnet == "" {
		vnetSubnet = "none (auto-generated)"
	}
	lines = append(lines, renderField("  VNet Subnet", vnetSubnet))
	podSubnet := np.PodSubnet
	if podSubnet == "" {
		podSubnet = "none"
	}
	lines = append(lines, renderField("  Pod Subnet", podSubnet))

	if len(np.NodeLabels) > 0 || len(np.NodeTaints) > 0 {
		lines = append(lines, "")
		lines = append(lines, sectionStyle.Render("  Kubernetes"))
		for k, v := range np.NodeLabels {
			lines = append(lines, renderField("    Label "+k, v))
		}
		for _, t := range np.NodeTaints {
			lines = append(lines, valueStyle.Render("    taint: "+t))
		}
	}

	lines = append(lines, "")
	status := helpSwitchTab + " | esc/ctrl+c: back | / ?: search | r: refresh pool | ↑/↓: scroll | q: quit"
	if d.loadingDetail {
		status = statusStyle.Render("  Reloading from Azure...") + "\n" + helpStyle.Render(status)
	} else if d.detailErr != "" {
		status = stoppedStyle.Render("  "+d.detailErr) + "\n" + helpStyle.Render(status)
	} else {
		status = helpStyle.Render(status)
	}
	lines = append(lines, status)
	_ = width
	return lines
}

// clusterDetailValueColumn is the rune index where values start (label + colon + pad).
const clusterDetailValueColumn = 30

func padLabelToValueColumn(label string) string {
	withColon := label + ":"
	n := visibleRuneLen(withColon)
	if n >= clusterDetailValueColumn {
		return withColon + " "
	}
	return withColon + strings.Repeat(" ", clusterDetailValueColumn-n)
}

func visibleRuneLen(s string) int {
	return len([]rune(ansiRegex.ReplaceAllString(s, "")))
}

func renderField(label, value string) string {
	return labelStyle.Render(padLabelToValueColumn(label)) + valueStyle.Render(value)
}

func renderFieldRaw(label, value string) string {
	return labelStyle.Render(padLabelToValueColumn(label)) + value
}

func isLetter(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

// truncateVisual truncates a string to maxWidth visible characters,
// preserving ANSI escape codes.
func truncateVisual(s string, maxWidth int) string {
	visibleLen := 0
	result := make([]byte, 0, len(s))
	i := 0
	for i < len(s) {
		// Check for ANSI escape sequence
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && !isLetter(s[j]) {
				j++
			}
			if j < len(s) {
				j++ // include the final letter
			}
			result = append(result, s[i:j]...)
			i = j
			continue
		}
		if visibleLen >= maxWidth {
			break
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		if size <= 0 {
			size = 1
		}
		result = append(result, s[i:i+size]...)
		visibleLen++
		i += size
	}
	// Append any remaining ANSI reset codes
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && !isLetter(s[j]) {
				j++
			}
			if j < len(s) {
				j++
			}
			result = append(result, s[i:j]...)
			i = j
		} else {
			i++
		}
	}
	return string(result)
}
