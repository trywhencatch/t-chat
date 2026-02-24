package main

import "github.com/charmbracelet/lipgloss"

var (
	chatBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 2)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#0e000c")).
			Padding(0, 1).
			MarginBottom(1)

	promptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	msgStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
)
