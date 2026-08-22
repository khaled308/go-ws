package websocket

import (
	"bufio"
	"fmt"
	"io"
)

func readFrame(reader *bufio.Reader) (Frame, error) {
	res := Frame{}

	first, err := reader.ReadByte()
	if err != nil {
		return Frame{}, err
	}

	second, err := reader.ReadByte()
	if err != nil {
		return Frame{}, err
	}

	fin := first&0x80 != 0
	opcode := first & 0x0f
	masked := second&0x80 != 0
	payloadLength := second & 0x7f

	if !masked {
		return Frame{}, fmt.Errorf("client frame is not masked")
	}

	var maskingKey [4]byte
	_, err = io.ReadFull(reader, maskingKey[:])
	if err != nil {
		return Frame{}, err
	}

	payload := make([]byte, payloadLength)

	_, err = io.ReadFull(reader, payload)
	if err != nil {
		return Frame{}, err
	}

	unmask(payload, maskingKey)

	res.FIN = fin
	res.Opcode = opcode
	res.Masked = masked
	res.PayloadLength = payloadLength
	res.MaskingKey = maskingKey
	res.Payload = payload

	return res, nil
}

func unmask(payload []byte, key [4]byte) {
	for i := range payload {
		payload[i] ^= key[i%4]
	}
}
