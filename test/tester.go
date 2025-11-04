package main

import (
	"fmt"
	"log"
	"net"
)

var running = true

func main() {

	for running {

		conn, err := net.Dial("tcp", "localhost:8080")
		if err != nil {
			log.Fatalf("Error accepting connection: %v", err)
		}

		var msg string
		fmt.Print(">>>")
		fmt.Scanln(&msg)
		switch msg {
		case "/quit":
			running = false
		}
		conn.Write([]byte(msg))
		go recieve(conn)
	}
}

func recieve(conn net.Conn) {
	defer conn.Close()

	var rec []byte
	conn.Read(rec)
	println("recieved back: ", string(rec))

}
