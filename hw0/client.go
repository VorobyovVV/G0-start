package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

const (
	serverAddr       = "localhost:8080"
	expectedResponse = "OK\n"
)

func main() {
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		log.Fatalf("failed to connect to %s: %v", serverAddr, err)
	}
	defer conn.Close()

	data, err := io.ReadAll(conn)
	if err != nil {
		log.Fatalf("failed to read server response: %v", err)
	}

	response := string(data)
	if response != expectedResponse {
		log.Fatalf("unexpected server response: got %q, want %q", response, expectedResponse)
	}

	fmt.Print(response)
}
