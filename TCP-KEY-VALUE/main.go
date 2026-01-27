package main

import (
    "bufio"
    "context"
    "fmt"
    "net"
    "os"
    "time"
)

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
    conn.SetReadDeadline(time.Now().Add(10 * time.Second))
    reader := bufio.NewReader(conn)
    for {
        select {
        case <-ctx.Done():
            fmt.Println("Server shutting down")
            return
        default:
            message, err := reader.ReadString('\n')
            if err != nil {
                fmt.Printf("Client error: %v\n", err)
                return
            }
            fmt.Fprintf(conn, "Echo: %s", message)
            conn.SetReadDeadline(time.Now().Add(10 * time.Second))
        }
    }
}