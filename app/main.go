package main

import (
	"fmt"
	"log"
	"net"
	"slices"
	"strings"
)

func main() {
	fmt.Println("Started TCP server...")

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		log.Fatal(err)
	}
	
	conn, err := l.Accept()
	if err != nil {
		log.Fatal(err)
	}
	handle(conn)
}

func handle(conn net.Conn) {
	defer conn.Close()

	buf := readRequest(conn)

	okayPaths := []string{"", "/", "/index.html"}
	words := strings.Fields(string(buf))

	if slices.Contains(okayPaths, words[1]) {
		writeResponse(conn, "HTTP/1.1 200 OK")
		return
	}

	writeResponse(conn, "HTTP/1.1 404 Not Found")
}

func readRequest(conn net.Conn) []byte {
	buf := make([]byte, 1024)

	_, err := conn.Read(buf)
	if err != nil {
		log.Fatal(err)
	}

	return buf
}

func writeResponse(conn net.Conn, response string) {
	_, err := conn.Write([]byte(response + "\r\n\r\n"))
	if err != nil {
		log.Fatal(err)
	}
}
