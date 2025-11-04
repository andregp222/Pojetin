package main

import (
	"fmt"
	"log"
	"net"
	"time"
)

const port = ":8080"

var running = true

var conns []net.Conn

func main() {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Error listening: %e", err)
	}
	defer listener.Close()

	println("Server listening on ", port)
	mainLoop(listener)
}

func mainLoop(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %s", err)
			continue
		}

		go handleConnections(conn)
	}
}

func handleConnections(conn net.Conn) {
	defer conn.Close()

	println("Accepted connection from %s\n", conn.RemoteAddr())

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		fmt.Println(err)
		return
	}
	msg := string(buf[:n])
	switch msg {
	case "oi":
		deadline := time.Now().Add(1 * time.Second)
		conn.SetWriteDeadline(deadline)
		_, err := conn.Write([]byte("vai toma no cu carai"))

		if err != nil {
			log.Printf("Error sending response: %v", err)
			return
		}
		println("sent response")
	}
	fmt.Printf("Received message: %s\n", msg)

	println("Connection from %s closed\n", conn.RemoteAddr())
}
