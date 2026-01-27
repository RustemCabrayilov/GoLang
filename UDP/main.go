package main

import (
	"fmt"
	"log"
	"net"
	"strings"
)

var storage = make(map[string]string)

func main() {
	fmt.Println("UDP Key-Value Store Server")

	addr, err := net.ResolveUDPAddr("udp", ":9001")
	if err != nil {
		fmt.Printf("Resolve error: %v\n", err)
		return
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatalln(err)
	}
	defer conn.Close()

	buf := make([]byte, 1024)

	for {
		n, clientAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Printf("Read error: %v\n", err)
			continue
		}

		go handlePacket(conn, clientAddr, string(buf[:n]))
	}
}

func handlePacket(conn *net.UDPConn, clientAddr *net.UDPAddr, line string) {
	parts := strings.Fields(line)

	switch strings.ToUpper(parts[0]) {
	case "SET":
		if len(parts) != 3 {
			conn.WriteToUDP([]byte("Wrong SET format\n"), clientAddr)
			return
		}
		key := parts[1]
		value := parts[2]
		storage[key] = value
		conn.WriteToUDP([]byte("OK\n"), clientAddr)

	case "GET":
		if len(parts) != 2 {
			conn.WriteToUDP([]byte("Wrong GET format\n"), clientAddr)
			return
		}
		key := parts[1]
		value, exists := storage[key]
		if !exists {
			conn.WriteToUDP([]byte("NOT FOUND\n"), clientAddr)
		} else {
			conn.WriteToUDP([]byte(value+"\n"), clientAddr)
		}
	default:
		conn.WriteToUDP([]byte("UNKNOWN COMMAND\n"), clientAddr)
	}
}
