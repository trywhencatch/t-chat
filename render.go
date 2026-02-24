package main

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case chatMsg:
		timeNow := time.Now().Format(time.Kitchen)
		formattedMsg := fmt.Sprintf("[ %s ] %s", timeNow, string(msg))
		m.messageList = append(m.messageList, formattedMsg)

		maxMessages := m.height - 10
		if maxMessages < 1 {
			maxMessages = 1
		}
		if len(m.messageList) > maxMessages {
			m.messageList = m.messageList[1:]
		}
		return m, waitForMessage(m.messageChan)

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			if strings.TrimSpace(m.message) != "" {
				SendMessage(m.message)
				m.message = ""
			}
			return m, nil
		case "backspace":
			if len(m.message) > 0 {
				m.message = m.message[:len(m.message)-1]
			}
			return m, nil
		default:
			if len(msg.String()) == 1 {
				m.message += msg.String()
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	if m.width == 0 {
		return "Initializing..."
	}

	var history strings.Builder
	for _, msg := range m.messageList {
		history.WriteString(msgStyle.Render("• "+msg) + "\n")
	}

	content := history.String()
	if content == "" {
		content = lipgloss.NewStyle().Faint(true).Render("Waiting for messages...")
	}

	currentChatBoxStyle := chatBoxStyle.Width(m.width - 6).Height(m.height - 8)

	title := titleStyle.Render(" TFI CHAT")
	mainBox := currentChatBoxStyle.Render(content)
	inputLine := promptStyle.Render("> ") + m.message + "█"
	help := lipgloss.NewStyle().Faint(true).Render("\n(enter: send | q: quit)")

	return lipgloss.JoinVertical(lipgloss.Left, title, mainBox, inputLine, help)
}
