package tui

import (
	"fmt"
	"strings"

	"github.com/hebo4096/ak9s/internal/azure"
)

const (
	detailTabManaged = 0
)

func (d *detailView) operationsTabIndex() int {
	return len(d.cluster.NodePools) + 1
}

func (d *detailView) isOperationsTab() bool {
	return d.tab == d.operationsTabIndex()
}

func (d *detailView) tabCount() int {
	// Managed cluster, each node pool, operation logs
	return 2 + len(d.cluster.NodePools)
}

func (d *detailView) clampTab() {
	if d.tab < 0 {
		d.tab = 0
	}
	max := d.tabCount() - 1
	if d.tab > max {
		d.tab = max
	}
}

func (d *detailView) tabLabel(tab int) string {
	if tab == detailTabManaged {
		return "Managed Cluster"
	}
	if tab == d.operationsTabIndex() {
		return "Failed Operation Logs"
	}
	np := d.cluster.NodePools[tab-1]
	suffix := nodePoolTypeLabel(np)
	return fmt.Sprintf("%s (%s)", np.Name, suffix)
}

func nodePoolTypeLabel(np azure.NodePool) string {
	switch np.Type {
	case "VirtualMachines":
		return "VM"
	case "AvailabilitySet":
		return "Availability Set"
	case "VirtualMachineScaleSets":
		return "VMSS"
	case "":
		return "VMSS"
	default:
		return np.Type
	}
}

func (d *detailView) cycleTab(delta int) {
	n := d.tabCount()
	if n <= 0 {
		return
	}
	d.tab = (d.tab + delta) % n
	if d.tab < 0 {
		d.tab += n
	}
	d.scroll = 0
	d.search.clearSearch()
}

func (d *detailView) renderTabBar(width int) string {
	d.clampTab()
	var parts []string
	for i := 0; i < d.tabCount(); i++ {
		label := d.tabLabel(i)
		if i == d.tab {
			parts = append(parts, selectedItemStyle.Render("["+label+"]"))
		} else {
			parts = append(parts, itemStyle.Render(" "+label+" "))
		}
	}
	line := strings.Join(parts, statusStyle.Render(" │ "))
	if visibleRuneLen(ansiRegex.ReplaceAllString(line, "")) > width {
		line = truncateVisual(line, width)
	}
	var b strings.Builder
	b.WriteString(" ")
	b.WriteString(line)
	b.WriteString("\n")
	b.WriteString(statusStyle.Render(strings.Repeat("─", min(width, 120))))
	b.WriteString("\n")
	return b.String()
}
