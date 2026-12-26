package tui

import (
	"fmt"
	"strings"

	"github.com/hebo4096/ak9s/internal/releases"
)

type releasesView struct {
	items  []releases.Release
	cursor int
	height int
}

func newReleasesView(items []releases.Release) releasesView {
	return releasesView{items: items, height: 20}
}

func (v *releasesView) up() {
	if v.cursor > 0 {
		v.cursor--
	}
}

func (v *releasesView) down() {
	if v.cursor < len(v.items)-1 {
		v.cursor++
	}
}

func (v *releasesView) render(width int) string {
	if width <= 0 {
		width = 120
	}
	var b strings.Builder

	if len(v.items) == 0 {
		b.WriteString(statusStyle.Render("  No releases loaded."))
		b.WriteString("\n")
		b.WriteString(helpStyle.Render(helpSwitchTab + " | r: refresh | q: quit"))
		return b.String()
	}

	b.WriteString(sectionStyle.Render("AKS Releases (GitHub)"))
	b.WriteString("\n")
	b.WriteString(statusStyle.Render(strings.Repeat("─", min(width, 120))))
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("  https://github.com/Azure/AKS/releases"))
	b.WriteString("\n\n")

	maxList := 6
	start := 0
	if v.cursor >= maxList {
		start = v.cursor - maxList + 1
	}
	end := start + maxList
	if end > len(v.items) {
		end = len(v.items)
	}

	for i := start; i < end; i++ {
		r := v.items[i]
		cursor := "  "
		if i == v.cursor {
			cursor = "> "
		}
		title := r.TagName
		if r.Name != "" {
			title = fmt.Sprintf("%s — %s", r.TagName, r.Name)
		}
		line := fmt.Sprintf("%s%s  (%s)", cursor, truncate(title, width-24), r.PublishedAt.Format("2006-01-02"))
		if i == v.cursor {
			b.WriteString(selectedItemStyle.Render(line))
		} else {
			b.WriteString(itemStyle.Render(line))
		}
		b.WriteString("\n")
	}

	status := fmt.Sprintf(" %d releases | %d/%d", len(v.items), v.cursor+1, len(v.items))
	b.WriteString(statusStyle.Render(status))
	b.WriteString("\n")
	b.WriteString(helpStyle.Render(helpSwitchTab + " | enter: open release | ↑/k ↓/j: select | r: refresh | q: quit"))
	return b.String()
}

func (v *releasesView) selected() *releases.Release {
	if len(v.items) == 0 || v.cursor >= len(v.items) {
		return nil
	}
	return &v.items[v.cursor]
}
