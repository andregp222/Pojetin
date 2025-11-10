package main

import (
	"fmt"
	"log"
	"net"
)

const port = ":8080"

type msg struct {
	text string
}

var unhandledMsgs []msg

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
			println("Error accepting connection: ", err)
			continue
		}

		go handleConnections(conn)
		go handleMsgs
	}
}

func handleConnections(conn net.Conn) {
	defer conn.Close()

	println("Accepted connection from ", conn.RemoteAddr())

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		fmt.Println(err)
		return
	}
	m := string(buf[:n])
	unhandledMsgs = append(unhandledMsgs, msg{text: m})
	println("Received message: ", m)

	println("Connection from ", conn.RemoteAddr(), "closed")
	println(len(unhandledMsgs))
}

func HandleMsgs(){
	//processos de handling de data
}

func ParseMsg(msg string) {

}
