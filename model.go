package main

import tea "github.com/charmbracelet/bubbletea"

type model struct {
	message     string
	messageList []string
	messageChan chan string
	width       int
	height      int
}

func initialModel(ch chan string) model {
	return model{
		message:     "",
		messageList: []string{},
		messageChan: ch,
	}
}

func (m model) Init() tea.Cmd {
	return waitForMessage(m.messageChan)
}