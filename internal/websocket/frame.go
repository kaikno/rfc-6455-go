package websocket

import ()

const (
	Text   byte = 1
	Binary byte = 2

	maxMessage = 1 << 20
)

type frame struct {
	final   bool
	opcode  byte
	payload []byte
}

type failure struct {
	code   uint16
	reason string
}

func (f *failure) Error() string { return f.reason }

var (
	errProtocol = &failure{1002, "invalid WebSocket frame"}

	errSize = &failure{1009, "message exceeds 1 MiB"}
)
