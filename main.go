package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
)


type chatMsg string

func main() {
	messages := make(chan string)
	go ListenAndPrint(messages)
	p := tea.NewProgram(initialModel(messages), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
	}
}
