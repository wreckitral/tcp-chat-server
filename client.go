package main

import (
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:7777")
	if err != nil {
		fmt.Errorf("failed to connect: %w", err)
	}
	conn.Write([]byte("hello"))

}
