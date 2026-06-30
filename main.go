package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	fmt.Println("Starting chat server...")
	tcpChatServer := newServer()

	go tcpChatServer.run()

	listener, err := net.Listen("tcp", ":8888")
	if err != nil {
		log.Fatalf("failed to start chat server: %v", err)
	}
	defer listener.Close()
	log.Println("Chat server successfully started...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("failed to accept connection")
			continue
		}

		go tcpChatServer.newClient(conn)
	}
}
