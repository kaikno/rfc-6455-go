package websocket

import (
	"errors"
)

const (
	continuation byte = 0
	Text         byte = 1
	Binary       byte = 2
	closeFrame   byte = 8
	ping         byte = 9
	pong         byte = 10
	maxMessage        = 1 << 20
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
	errText     = &failure{1007, "invalid UTF-8"}
	errSize     = &failure{1009, "message exceeds 1 MiB"}
	ErrClosed   = errors.New("peer closed WebSocket")
)
