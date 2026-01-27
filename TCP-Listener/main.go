package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":9000")
	fmt.Println("Server started on 9000 port")
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Client disconnected")
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		_, err = conn.Write([]byte("Echo:" + msg))
		fmt.Println("Received message from connection:", msg)
		if err != nil {
			fmt.Println("Write error:", err)
			return
		}
	}

}
