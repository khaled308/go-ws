package websocket

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
)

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
	request, err := parseRequest(fullRequest)

	if err != nil {
		fmt.Println("Error parsing request:", err)
		return
	}

	var response string
	if isWebSocketUpgrade(request) {
		accept := generateAcceptKey(request.Headers["sec-websocket-key"])
		response = buildHandshakeResponse(accept)
		fmt.Println("websocket connection")
	} else {
		response = "HTTP/1.1 200 ok\r\nCONTENT-TYPE:text/plain\r\n\r\n"
	}

	conn.Write([]byte(response))

}
