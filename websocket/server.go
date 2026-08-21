package websocket

import (
	"fmt"
	"net"
)

func Start(URL string) {
	listener, err := net.Listen("tcp", URL)

	if err != nil {
		fmt.Println("Error:", err)
	}

	defer listener.Close()
	fmt.Println("TCP server listening")

	for {
		conn, err := listener.Accept()

		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		fmt.Println("Client Connected")

		go handleClient(conn)
	}
}
