package tui

import (
	"os"
	"os/signal"

	tea "github.com/charmbracelet/bubbletea"
)

type sigIntMsg struct{}

func listenForSigInt() tea.Cmd {
	return func() tea.Msg {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, os.Interrupt)
		defer signal.Stop(ch)
		<-ch
		return sigIntMsg{}
	}
}

func (m Model) handleSigInt() (Model, tea.Cmd) {
	nm, cmd := m.handleCtrlC(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd != nil {
		return nm, cmd
	}
	return nm, listenForSigInt()
}
