package tui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) detailInterruptFollowUp() bool {
	if m.state == viewDetail && m.detail != nil && m.detail.search.swallowInterruptFollowUp() {
		return true
	}
	if m.state == viewReleaseDetail && m.releaseDetail != nil && m.releaseDetail.search.swallowInterruptFollowUp() {
		return true
	}
	return false
}

// vimSearchEngaged is true while typing a search or showing committed results (query / status).
func (m Model) vimSearchEngaged() bool {
	if m.state == viewDetail && m.detail != nil {
		s := &m.detail.search
		return s.inputActive || s.query != ""
	}
	if m.state == viewReleaseDetail && m.releaseDetail != nil {
		s := &m.releaseDetail.search
		return s.inputActive || s.query != ""
	}
	return false
}

func (m Model) clearVimSearch() (Model, tea.Cmd) {
	if m.state == viewDetail && m.detail != nil {
		m.detail.search.clearSearch()
		return m, nil
	}
	if m.state == viewReleaseDetail && m.releaseDetail != nil {
		m.releaseDetail.search.clearSearch()
		return m, nil
	}
	return m, nil
}

// backToListFromDetail leaves cluster/release detail when search is not engaged.
func (m Model) backToListFromDetail() (Model, tea.Cmd) {
	if m.vimSearchEngaged() {
		return m.clearVimSearch()
	}
	if m.state == viewReleaseDetail {
		m.state = viewList
		m.listTab = tabReleases
		return m, nil
	}
	if m.state == viewDetail {
		m.state = viewList
		return m, nil
	}
	return m, nil
}

func (m Model) cancelCommandMode() (Model, tea.Cmd) {
	m.state = viewList
	m.commandBuf = ""
	m.completions = nil
	m.completionIdx = 0
	return m, nil
}

func (m Model) handleCtrlC(_ tea.KeyMsg) (Model, tea.Cmd) {
	if m.regionPicker.active {
		m.regionPicker.close()
		return m, nil
	}
	if m.state == viewCommand {
		return m.cancelCommandMode()
	}
	if m.vimSearchEngaged() {
		return m.clearVimSearch()
	}
	if m.detailInterruptFollowUp() {
		return m, nil
	}
	if m.state == viewDetail || m.state == viewReleaseDetail {
		return m.backToListFromDetail()
	}
	return m, tea.Quit
}
