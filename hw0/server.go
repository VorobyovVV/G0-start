package main

import (
	"log"
	"net"
)

const (
	listenAddr = ":8080"
	response   = "OK\n"
)

func main() {
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", listenAddr, err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			// Продолжаем принимать подключения, даже если одно из них завершилось ошибкой.
			log.Printf("failed to accept connection: %v", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	if _, err := conn.Write([]byte(response)); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
