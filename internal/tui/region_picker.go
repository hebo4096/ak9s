package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

const regionPickerMaxVisible = 8

type regionPicker struct {
	active bool
	filter string
	cursor int
}

func (p *regionPicker) close() {
	p.active = false
	p.filter = ""
	p.cursor = 0
}

func (p *regionPicker) begin(current string, candidates []string) {
	p.active = true
	p.filter = ""
	p.cursor = 0
	p.snapCursorToCurrent(current, candidates)
}

func (p *regionPicker) snapCursorToCurrent(current string, candidates []string) {
	filtered := p.filtered(candidates)
	for i, c := range filtered {
		if strings.EqualFold(c, current) {
			p.cursor = i
			return
		}
	}
	p.clampCursor(filtered)
}

func (p *regionPicker) filtered(candidates []string) []string {
	f := strings.ToLower(strings.TrimSpace(p.filter))
	if f == "" {
		return nil
	}
	var out []string
	for _, c := range candidates {
		if strings.HasPrefix(strings.ToLower(c), f) {
			out = append(out, c)
		}
	}
	return out
}

func (p *regionPicker) clampCursor(filtered []string) {
	if len(filtered) == 0 {
		p.cursor = 0
		return
	}
	if p.cursor >= len(filtered) {
		p.cursor = len(filtered) - 1
	}
	if p.cursor < 0 {
		p.cursor = 0
	}
}

func (p *regionPicker) up(candidates []string) {
	filtered := p.filtered(candidates)
	if len(filtered) == 0 {
		return
	}
	if p.cursor > 0 {
		p.cursor--
	}
}

func (p *regionPicker) down(candidates []string) {
	filtered := p.filtered(candidates)
	if len(filtered) == 0 {
		return
	}
	if p.cursor < len(filtered)-1 {
		p.cursor++
	}
}

// commitLocation returns the region to query, or "" if nothing selected.
func (p *regionPicker) commitLocation(candidates []string) string {
	filtered := p.filtered(candidates)
	p.clampCursor(filtered)
	if len(filtered) > 0 {
		return filtered[p.cursor]
	}
	raw := strings.TrimSpace(p.filter)
	if raw == "" {
		return ""
	}
	return strings.ToLower(strings.ReplaceAll(raw, " ", ""))
}

func (m Model) regionPickerCandidates() []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(azurePhysicalRegions)+len(m.list.clusters))
	add := func(loc string) {
		loc = strings.TrimSpace(loc)
		if loc == "" {
			return
		}
		key := strings.ToLower(loc)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, loc)
	}
	for _, loc := range azurePhysicalRegions {
		add(loc)
	}
	for _, c := range m.list.clusters {
		add(c.Location)
	}
	sortStringsFold(out)
	return out
}

func sortStringsFold(ss []string) {
	if len(ss) < 2 {
		return
	}
	// Simple sort by lower case — lists are small.
	for i := 0; i < len(ss); i++ {
		for j := i + 1; j < len(ss); j++ {
			if strings.ToLower(ss[i]) > strings.ToLower(ss[j]) {
				ss[i], ss[j] = ss[j], ss[i]
			}
		}
	}
}

func (m Model) renderRegionPicker(width int) string {
	candidates := m.regionPickerCandidates()
	filtered := m.regionPicker.filtered(candidates)
	cursor := m.regionPicker.cursor
	if len(filtered) > 0 {
		if cursor >= len(filtered) {
			cursor = len(filtered) - 1
		}
	} else {
		cursor = 0
	}

	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(sectionStyle.Render("  Region"))
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("  Type a prefix (e.g. east → eastus, eastasia). Enter loads catalog."))

	start := 0
	if len(filtered) > regionPickerMaxVisible {
		start = cursor - regionPickerMaxVisible/2
		if start < 0 {
			start = 0
		}
		if start+regionPickerMaxVisible > len(filtered) {
			start = len(filtered) - regionPickerMaxVisible
		}
		if start < 0 {
			start = 0
		}
	}
	end := start + regionPickerMaxVisible
	if end > len(filtered) {
		end = len(filtered)
	}

	if len(filtered) == 0 {
		b.WriteString("\n")
		if strings.TrimSpace(m.regionPicker.filter) == "" {
			b.WriteString(statusStyle.Render("  (start typing a region name)"))
		} else {
			b.WriteString(statusStyle.Render("  (no match — Enter to try “" + m.regionPicker.commitLocation(candidates) + "”)"))
		}
	} else {
		for i := start; i < end; i++ {
			if i == cursor {
				b.WriteString("\n")
				b.WriteString(selectedItemStyle.Render("  ▸ " + filtered[i]))
			} else {
				b.WriteString("\n")
				b.WriteString(itemStyle.Render("    " + filtered[i]))
			}
		}
	}

	b.WriteString("\n")
	b.WriteString(commandStyle.Render(m.regionPicker.filter + "█"))
	b.WriteString(helpStyle.Render("  ↑/↓: select · enter: load · esc: close · /: reopen · " + helpSwitchTab))
	return b.String()
}

func (m Model) handleRegionPickerKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	candidates := m.regionPickerCandidates()

	if keyIsCtrlC(msg) {
		m.regionPicker.close()
		return m, nil
	}

	switch msg.String() {
	case "esc":
		m.regionPicker.close()
		return m, nil
	case "enter":
		loc := m.regionPicker.commitLocation(candidates)
		if loc == "" {
			return m, nil
		}
		sub := m.selectedSub
		if sub == "" {
			m.regionPicker.close()
			m.versionsErr = fmt.Errorf("no subscription selected")
			return m, nil
		}
		m.versionsLocation = loc
		m.versionsSub = sub
		m.regionPicker.close()
		m.versionsLoading = true
		m.versionsErr = nil
		return m, m.loadRegionVersions(m.versionsSub, m.versionsLocation)
	case "up":
		m.regionPicker.up(candidates)
		return m, nil
	case "down":
		m.regionPicker.down(candidates)
		return m, nil
	case "backspace":
		runes := []rune(m.regionPicker.filter)
		if len(runes) > 0 {
			m.regionPicker.filter = string(runes[:len(runes)-1])
			m.regionPicker.cursor = 0
			m.regionPicker.clampCursor(m.regionPicker.filtered(candidates))
		}
		return m, nil
	default:
		if text, ok := keyMsgInsertText(msg); ok {
			m.regionPicker.filter += text
			m.regionPicker.cursor = 0
			m.regionPicker.clampCursor(m.regionPicker.filtered(candidates))
		}
		return m, nil
	}
}
