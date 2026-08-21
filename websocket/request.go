package websocket

import (
	"fmt"
	"strings"
)

type Request struct {
	Method  string
	Path    string
	Version string
	Headers map[string]string
}

func parseRequest(raw string) (Request, error) {
	req := Request{}
	req.Headers = make(map[string]string)

	lines := strings.Split(raw, "\r\n")

	requestLine := strings.Split(lines[0], " ")

	if len(requestLine) != 3 {
		return req, fmt.Errorf("invalid request line")
	}

	req.Method = requestLine[0]
	req.Path = requestLine[1]
	req.Version = requestLine[2]

	for _, line := range lines[1:] {
		if line == "" {
			break
		}

		header := strings.SplitN(line, ": ", 2)

		key := strings.ToLower(strings.TrimSpace(header[0]))
		value := strings.TrimSpace(header[1])

		req.Headers[key] = value
	}

	return req, nil
}
