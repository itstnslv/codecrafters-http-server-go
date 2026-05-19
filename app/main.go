package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	fmt.Println("Started TCP server...")

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}
	
	conn, err := l.Accept()
	if err != nil {
		fmt.Println("Error accepting connection: ", err.Error())
		os.Exit(1)
	}

	_, err = fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\n\r\n")
	if err != nil {
		fmt.Printf("Error writing a response: %s", err.Error())
		os.Exit(1)
	}
}
