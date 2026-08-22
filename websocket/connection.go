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
		conn.Write([]byte(response))

		for {
			frame, err := readFrame(reader)

			if err != nil {
				if err == io.EOF {
					fmt.Println("client disconnected")
					return
				}

				fmt.Println("Frame error:", err)
				return
			}

			fmt.Printf(
				"FIN=%v Opcode=%d Masked=%v Length=%d Payload=%q\n",
				frame.FIN,
				frame.Opcode,
				frame.Masked,
				frame.PayloadLength,
				frame.Payload,
			)
		}
	} else {
		response = "HTTP/1.1 400 ok\r\nCONTENT-TYPE:text/plain\r\n\r\nInvalid request\r\n"
		conn.Write([]byte(response))
	}
}
