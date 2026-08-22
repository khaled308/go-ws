package websocket

type Frame struct {
	FIN           bool
	Opcode        byte
	Masked        bool
	PayloadLength uint8
	MaskingKey    [4]byte
	Payload       []byte
}
