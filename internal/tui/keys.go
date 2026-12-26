package tui

import tea "github.com/charmbracelet/bubbletea"

func keyIsCtrlC(msg tea.KeyMsg) bool {
	if msg.String() == "ctrl+c" || msg.Type == tea.KeyCtrlC {
		return true
	}
	// Some terminals deliver interrupt as ETX (ASCII 3) in KeyRunes.
	return msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == '\x03'
}

func keyIsSlash(msg tea.KeyMsg) bool {
	if msg.String() == "/" {
		return true
	}
	return msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == '/'
}

func keyIsEnter(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyEnter || msg.String() == "enter"
}

func keyIsQuestion(msg tea.KeyMsg) bool {
	if msg.String() == "?" {
		return true
	}
	return msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && msg.Runes[0] == '?'
}

// keyMsgInsertText returns printable text for command/search buffers (includes space).
func keyMsgInsertText(msg tea.KeyMsg) (string, bool) {
	if msg.Type == tea.KeyRunes && len(msg.Runes) > 0 {
		return string(msg.Runes), true
	}
	if msg.Type == tea.KeySpace || msg.String() == " " {
		return " ", true
	}
	return "", false
}
