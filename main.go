package main

import (
	"errors"
	"fmt"
	"net"
	"net-cat/internal/chat"
	"net-cat/internal/server"
	"net-cat/internal/session"
	"os"
	"time"
)

// parsePort selects the default port or validates one digits-only argument.
// Its errors contain the exact CLI messages required by the startup tasks.
func parsePort(p []string) (int, error) {
	if len(p) == 0 {
		return 8989, nil
	}
	if len(p) > 1 {
		return 0, errors.New("[USAGE]: ./TCPChat $port")
	}
	if p[0] == "" {
		return 0, errors.New("Invalid port. Please use a port number between 1 and 65535.\n[USAGE]: ./TCPChat $port")
	}
	// Parse manually using the allowed packages; leading zeros remain valid.
	port := 0
	for _, d := range p[0] {
		if d < '0' || d > '9' {
			return 0, errors.New("Invalid port. Please use a port number between 1 and 65535.\n[USAGE]: ./TCPChat $port")
		}
		port = port * 10
		dig := int(d - '0')
		port += dig
		// Check each digit so even a very long argument cannot overflow int.
		if port > 65535 {
			return 0, errors.New("Invalid port. Please use a port number between 1 and 65535.\n[USAGE]: ./TCPChat $port")
		}
	}
	if port == 0 {
		return 0, errors.New("Invalid port. Please use a port number between 1 and 65535.\n[USAGE]: ./TCPChat $port")
	}
	return port, nil
}

func main() {
	// Exclude the executable name and reject invalid arguments before listening.
	port, err := parsePort(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// An empty host binds to available interfaces, allowing LAN connections.
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	defer listener.Close()

	fmt.Printf("Listening on the port :%d\n", port)

	// Every connection shares this room and the server's admission counter.
	room := chat.NewRoom(time.Now)
	srv := server.NewServer(session.Start, room)

	for {
		conn, err := listener.Accept()

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		// Name entry may block; a separate goroutine keeps Accept available.
		go srv.HandleConnection(conn)
	}
}
