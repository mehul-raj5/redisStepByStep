package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
)

func handleconn(ctx context.Context, conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		args, err := readRESP(reader)
		if err != nil {
			fmt.Println("Error reading RESP:", err)
			return
		}

		resp, err := handleCommand(ctx, args)
		if err != nil {
			writer.Write([]byte(fmt.Sprintf("-%s\r\n", err.Error())))
			writer.Flush()
			continue
		}

		writer.Write([]byte(resp))
		writer.Flush()
	}
}

func main() {
	listener, err := net.Listen("tcp", ":8081")
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	startCmdHistoryWriter()
	loadcmd()
	fmt.Println("Redis like server running on :8081")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleconn(ctx, conn)
	}
}
