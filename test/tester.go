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

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		fmt.Println(err)
		return
	}
	println("recieved back: ", string(buf[:n]))

}
