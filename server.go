package main

import (
	"fmt"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":7777")
	if err != nil {
		fmt.Errorf("failed to listen: %w", err)
	}

	conn, err := listener.Accept()
	if err != nil {
		fmt.Errorf("failed to connect: %w", err)
	}

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)

	if err != nil {
		fmt.Errorf("failed to read: %w", err)
	}

	fmt.Println(string(buf[:n]))
}
