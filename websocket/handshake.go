package websocket

import (
	"crypto/sha1"
	"encoding/base64"
	"strings"
)

const GUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func isWebSocketUpgrade(req Request) bool {
	upgrade := strings.EqualFold(
		req.Headers["upgrade"],
		"websocket",
	)

	connection := strings.Contains(
		strings.ToLower(req.Headers["connection"]),
		"upgrade",
	)

	version := req.Headers["sec-websocket-version"] == "13"

	key := req.Headers["sec-websocket-key"] != ""

	return upgrade && connection && version && key
}

func generateAcceptKey(key string) string {
	h := sha1.New()
	h.Write([]byte(key + GUID))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func buildHandshakeResponse(accept string) string {
	var res strings.Builder

	res.WriteString("HTTP/1.1 101 Switching Protocols\r\n")
	res.WriteString("Upgrade: websocket\r\n")
	res.WriteString("Connection: Upgrade\r\n")
	res.WriteString("Sec-WebSocket-Accept: " + accept + "\r\n\r\n")

	return res.String()
}
