package websocket

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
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

func handleClient(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	var builder strings.Builder

	for {
		chunk := make([]byte, 1024)
		n, err := reader.Read(chunk)

		if n > 0 {
			builder.Write(chunk[:n])
		}

		if strings.Contains(builder.String(), "\r\n\r\n") {
			break
		}

		if err != nil {
			if err == io.EOF {
				fmt.Println("disconnected")
				break
			}

			fmt.Println("Read error:", err)
			return
		}
	}

	fullRequest := builder.String()
	fmt.Println(fullRequest)

	response := []byte("HTTP/1.1 200 ok\r\nCONTENT-TYPE:text/plain\r\n\r\nHello World")

	conn.Write(response)

}
