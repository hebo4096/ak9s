package tui

import (
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// vimSearcher provides vim-like / ? n N search on scrollable detail text.
type vimSearcher struct {
	inputActive         bool
	inputBackward       bool
	input               string
	query               string
	matches             []searchMatch
	matchIdx            int
	statusMsg           string
	interruptGraceUntil time.Time
}

type searchMatch struct {
	line int
	col  int // byte offset in plain text (no ANSI)
}

func (v *vimSearcher) begin(backward bool) {
	v.inputActive = true
	v.inputBackward = backward
	v.input = ""
	v.statusMsg = ""
}

func (v *vimSearcher) cancelInput() {
	v.inputActive = false
	v.input = ""
	v.interruptGraceUntil = time.Now().Add(200 * time.Millisecond)
}

func (v *vimSearcher) swallowInterruptFollowUp() bool {
	if time.Now().Before(v.interruptGraceUntil) {
		v.interruptGraceUntil = time.Time{}
		return true
	}
	return false
}

func (v *vimSearcher) clearHits() {
	v.query = ""
	v.matches = nil
	v.matchIdx = 0
	v.statusMsg = ""
}

// clearSearch drops both in-progress input and committed results (e.g. "word 1/N" status).
func (v *vimSearcher) clearSearch() {
	v.cancelInput()
	v.clearHits()
}

func (v *vimSearcher) handleInput(msg tea.KeyMsg) {
	switch msg.String() {
	case "esc":
		v.cancelInput()
	case "enter":
		v.inputActive = false
	case "backspace":
		if len(v.input) > 0 {
			runes := []rune(v.input)
			v.input = string(runes[:len(runes)-1])
		}
	default:
		if text, ok := keyMsgInsertText(msg); ok {
			v.input += text
		}
	}
}

func (v *vimSearcher) reapply(lines []string) {
	if v.query == "" {
		return
	}
	prev := v.matchIdx
	v.matches = findSearchMatches(lines, v.query)
	if len(v.matches) == 0 {
		v.statusMsg = "Pattern not found: " + v.query
		v.matchIdx = 0
		return
	}
	v.statusMsg = ""
	if prev >= len(v.matches) {
		v.matchIdx = len(v.matches) - 1
	} else {
		v.matchIdx = prev
	}
}

func (v *vimSearcher) commit(lines []string) {
	v.inputActive = false
	v.query = v.input
	v.input = ""
	if v.query == "" {
		v.clearHits()
		return
	}
	v.matches = findSearchMatches(lines, v.query)
	if len(v.matches) == 0 {
		v.statusMsg = "Pattern not found: " + v.query
		v.matchIdx = 0
		return
	}
	v.statusMsg = ""
	v.matchIdx = 0
	if v.inputBackward {
		v.matchIdx = len(v.matches) - 1
	}
}

func (v *vimSearcher) repeat(backward bool) {
	if v.query == "" || len(v.matches) == 0 {
		return
	}
	if backward {
		v.matchIdx--
		if v.matchIdx < 0 {
			v.matchIdx = len(v.matches) - 1
		}
	} else {
		v.matchIdx++
		if v.matchIdx >= len(v.matches) {
			v.matchIdx = 0
		}
	}
}

func findSearchMatches(lines []string, query string) []searchMatch {
	if query == "" {
		return nil
	}
	q := strings.ToLower(query)
	var out []searchMatch
	for li, line := range lines {
		plain := ansiRegex.ReplaceAllString(line, "")
		lower := strings.ToLower(plain)
		start := 0
		for {
			idx := strings.Index(lower[start:], q)
			if idx < 0 {
				break
			}
			col := start + idx
			out = append(out, searchMatch{line: li, col: col})
			start = col + len(q)
			if start >= len(lower) {
				break
			}
		}
	}
	return out
}

func (v *vimSearcher) scrollToMatch(scroll *int, maxLines int) {
	if len(v.matches) == 0 || maxLines < 1 {
		return
	}
	line := v.matches[v.matchIdx].line
	target := line - maxLines/4
	if target < 0 {
		target = 0
	}
	*scroll = target
}

func (v *vimSearcher) prompt() string {
	if !v.inputActive {
		return ""
	}
	prefix := "/"
	if v.inputBackward {
		prefix = "?"
	}
	return commandStyle.Render(prefix + v.input + "█")
}

func searchFooterReserve(v *vimSearcher) int {
	if v == nil {
		return 0
	}
	if v.inputActive {
		return 1
	}
	if searchStatusLine(v) != "" {
		return 1
	}
	return 0
}

func searchStatusLine(v *vimSearcher) string {
	if v == nil {
		return ""
	}
	if v.statusMsg != "" {
		return stoppedStyle.Render("  " + v.statusMsg)
	}
	if v.query != "" && len(v.matches) > 0 {
		return "  " + statusMsgStyle.Render(v.query) + " " +
			statusStyle.Render(strconv.Itoa(v.matchIdx+1)+"/"+strconv.Itoa(len(v.matches)))
	}
	return ""
}

func applySearchHighlights(lines []string, v *vimSearcher, firstGlobalLine int) []string {
	if v.query == "" || len(v.matches) == 0 {
		return lines
	}
	current := v.matches[v.matchIdx]
	out := make([]string, len(lines))
	for i, line := range lines {
		globalLine := firstGlobalLine + i
		var lineMatches []searchMatch
		for _, m := range v.matches {
			if m.line == globalLine {
				lineMatches = append(lineMatches, m)
			}
		}
		curCol := -1
		if current.line == globalLine {
			curCol = current.col
		}
		out[i] = highlightPlainMatches(line, v.query, lineMatches, curCol)
	}
	return out
}

func highlightPlainMatches(styledLine, query string, matches []searchMatch, currentCol int) string {
	plain := ansiRegex.ReplaceAllString(styledLine, "")
	if plain == "" || query == "" || len(matches) == 0 {
		return styledLine
	}
	var b strings.Builder
	pos := 0
	for _, m := range matches {
		if m.col < 0 || m.col > len(plain) {
			continue
		}
		if m.col < pos {
			continue
		}
		if m.col > pos {
			b.WriteString(plain[pos:m.col])
		}
		end := m.col + len(query)
		if end > len(plain) {
			end = len(plain)
		}
		chunk := plain[m.col:end]
		if m.col == currentCol {
			b.WriteString(searchCurrentStyle.Render(chunk))
		} else {
			b.WriteString(searchMatchStyle.Render(chunk))
		}
		pos = end
	}
	if pos < len(plain) {
		b.WriteString(plain[pos:])
	}
	return b.String()
}

// searchFirstGlobalLine is the global buildLines() index of lines[0] (0 for full-body scroll).
func renderScrollable(lines []string, scroll, maxLines, width int, search *vimSearcher, searchFirstGlobalLine int) string {
	if search != nil && search.query != "" && len(search.matches) > 0 {
		lines = applySearchHighlights(lines, search, searchFirstGlobalLine)
	}

	maxScroll := len(lines) - maxLines
	if maxScroll < 0 {
		maxScroll = 0
	}
	if scroll > maxScroll {
		scroll = maxScroll
	}
	if scroll < 0 {
		scroll = 0
	}
	end := scroll + maxLines
	if end > len(lines) {
		end = len(lines)
	}
	visible := lines[scroll:end]
	if width > 0 {
		for i, line := range visible {
			visible[i] = truncateVisual(line, width)
		}
	}
	return strings.Join(visible, "\n")
}

var (
	searchMatchStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("#3D3D3D")).
				Foreground(lipgloss.Color("#FFFFFF"))

	searchCurrentStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("#DBAC34")).
				Foreground(lipgloss.Color("#1A1A1A")).
				Bold(true)
)
