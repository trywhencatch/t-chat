package main

import (
	"net"

	tea "github.com/charmbracelet/bubbletea"
)

func ListenAndPrint(messages chan string) {
	addr, err := net.ResolveUDPAddr("udp", ":8888")
	if err != nil {
		return
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		messages <- "System: Error - Port 8888 is already in use!"
		return
	}
	defer conn.Close()
	for {
		buf := make([]byte, 1024)
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		messages <- string(buf[:n])
	}
}

func SendMessage(text string) {
	target, _ := net.ResolveUDPAddr("udp", "255.255.255.255:8888")
	conn, _ := net.DialUDP("udp", nil, target)
	defer conn.Close()
	conn.Write([]byte(text))
}

func waitForMessage(msgChan chan string) tea.Cmd {
	return func() tea.Msg {
		str := <-msgChan
		return chatMsg(str)
	}
}
