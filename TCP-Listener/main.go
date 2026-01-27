package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

var storage = make(map[string]string)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Printf("Listen error: %v\n", err)
		os.Exit(1)
	}
	defer listener.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fmt.Println("Server running on :8080")
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Accept error: %v\n", err)
			continue
		}
		go handleConnectionWithTimeout(ctx, conn)
	}
}

func handleConnectionWithTimeout(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(conn)
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Server shutting down")
			return
		default:
			line, err := reader.ReadString('\n')
			if err != nil {
				fmt.Printf("Client error: %v\n", err)
				return
			}
			line = strings.TrimSpace(line)
			parts := strings.Fields(line)
			fmt.Println(parts)
			if len(parts) < 1 {
				conn.Write([]byte("EMPTY COMMAND\n"))
				continue
			}
			action := strings.ToUpper(parts[0])
			switch action {
			case "SET":
				if len(parts) != 3 {
					conn.Write([]byte("Invalid SET format\n"))
                     continue
				}
				key := parts[1]
				value := parts[2]
				storage[key] = value
				conn.Write([]byte("OK\n"))
			case "GET":
				if len(parts) != 2 {
					conn.Write([]byte("INVALID GET COMMAND\n"))
					continue
				}
				key := parts[1]
				value, exists := storage[key]
				if !exists {
					conn.Write([]byte("NOT FOUND\n"))
				} else {
					conn.Write([]byte(value + "\n"))
				}
			case "EXIT":
				conn.Write([]byte("BYE\n"))
				return
			default:
				conn.Write([]byte("UNKNOWN COMMAND\n"))
			}
			conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		}
	}
}
