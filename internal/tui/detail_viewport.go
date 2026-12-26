package tui

func (m Model) terminalWidth() int {
	if m.width > 0 {
		return m.width
	}
	return 120
}

func (m Model) terminalHeight() int {
	if m.height > 0 {
		return m.height
	}
	return 40
}

// scrollContentBudget is the visual row budget below header and optional search footer.
func (m Model) scrollContentBudget(header string, footerSearch *vimSearcher) int {
	w := m.terminalWidth()
	h := m.terminalHeight()
	footer := searchFooterReserve(footerSearch)
	budget := h - countVisualLines(header, w) - footer
	if budget < 1 {
		return 1
	}
	return budget
}

// detailContentBudget is the visual row budget for scrollable cluster detail body.
func (m Model) detailContentBudget(header string) int {
	var footerSearch *vimSearcher
	if m.detail != nil {
		footerSearch = &m.detail.search
	}
	return m.scrollContentBudget(header, footerSearch)
}

func pickMaxLogicalLines(lines []string, scroll, width, visualBudget int) int {
	if len(lines) == 0 {
		return 1
	}
	remaining := len(lines) - scroll
	if remaining < 1 {
		return 1
	}
	for max := remaining; max >= 1; max-- {
		// Measure without search highlights (highlights are visual-only; wrong line maps can panic).
		chunk := renderScrollable(lines, scroll, max, width, nil, 0)
		if countVisualLines(chunk, width) <= visualBudget {
			return max
		}
	}
	return 1
}

func (m Model) detailScrollBudget(header string) int {
	budget := m.detailContentBudget(header)
	if m.detail != nil {
		w := m.terminalWidth()
		tabs := m.detail.renderTabBar(w)
		budget -= countVisualLines(tabs, w)
	}
	if budget < 1 {
		return 1
	}
	return budget
}

func (m Model) clusterDetailMaxLines(lines []string, scroll int) int {
	if m.detail == nil {
		return 1
	}
	header := m.renderHeader()
	budget := m.detailScrollBudget(header)
	return pickMaxLogicalLines(lines, scroll, m.terminalWidth(), budget)
}

func (d *detailView) clampScrollWithBudget(width int, lines []string, visualBudget int, search *vimSearcher) {
	maxLines := pickMaxLogicalLines(lines, d.scroll, width, visualBudget)
	maxScroll := len(lines) - maxLines
	if maxScroll < 0 {
		maxScroll = 0
	}
	if d.scroll > maxScroll {
		d.scroll = maxScroll
	}
	if d.scroll < 0 {
		d.scroll = 0
	}
}

func (m Model) detailScrollViewportLines() int {
	if m.detail == nil {
		return 1
	}
	lines := m.detail.buildLines(m.terminalWidth())
	return m.clusterDetailMaxLines(lines, m.detail.scroll)
}

func (m Model) clusterDetailScrollStep(delta int) Model {
	if m.detail == nil || m.state != viewDetail {
		return m
	}
	w := m.terminalWidth()
	lines := m.detail.buildLines(w)
	header := m.renderHeader()
	budget := m.detailScrollBudget(header)
	if delta < 0 {
		m.detail.up()
	} else {
		m.detail.down()
	}
	m.detail.clampScrollWithBudget(w, lines, budget, &m.detail.search)
	return m
}

func (m Model) releaseDetailScrollBudget(header string) int {
	if m.releaseDetail == nil {
		return 1
	}
	w := m.terminalWidth()
	budget := m.scrollContentBudget(header, &m.releaseDetail.search)
	meta := countVisualLines(m.releaseDetail.metaBlock(w), w)
	budget -= meta
	if budget < 1 {
		return 1
	}
	return budget
}

func (m Model) releaseDetailMaxLines(lines []string, scroll int) int {
	if m.releaseDetail == nil {
		return 1
	}
	header := m.renderHeader()
	budget := m.releaseDetailScrollBudget(header)
	return pickMaxLogicalLines(lines, scroll, m.terminalWidth(), budget)
}

func (m Model) releaseDetailScrollViewportLines() int {
	if m.releaseDetail == nil {
		return 1
	}
	w := m.terminalWidth()
	lines := m.releaseDetail.scrollableLines(w)
	return m.releaseDetailMaxLines(lines, m.releaseDetail.scroll)
}

func (m Model) releaseDetailScrollToMatch() Model {
	if m.releaseDetail == nil {
		return m
	}
	w := m.terminalWidth()
	header := m.renderHeader()
	budget := m.releaseDetailScrollBudget(header)
	vp := m.releaseDetailScrollViewportLines()
	m.releaseDetail.scrollToMatchInBody(vp, w, budget)
	return m
}

func (m Model) releaseDetailScrollStep(delta int) Model {
	if m.releaseDetail == nil || m.state != viewReleaseDetail {
		return m
	}
	w := m.terminalWidth()
	header := m.renderHeader()
	budget := m.releaseDetailScrollBudget(header)
	lines := m.releaseDetail.scrollableLines(w)
	if delta < 0 {
		m.releaseDetail.up()
	} else {
		m.releaseDetail.down()
	}
	m.releaseDetail.clampScrollWithBudget(w, lines, budget, &m.releaseDetail.search)
	return m
}
