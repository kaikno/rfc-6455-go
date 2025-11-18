package websocket

import (
	"encoding/binary"
	"errors"
	"unicode/utf8"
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

func validateClose(p []byte) error {
	if len(p) == 0 {
		return nil
	}
	if len(p) == 1 {
		return errProtocol
	}
	code := binary.BigEndian.Uint16(p)
	switch code {
	case 1000, 1001, 1002, 1003, 1007, 1008, 1009, 1010, 1011, 1012, 1013, 1014:
	default:
		if code < 3000 || code >= 5000 {
			return errProtocol
		}
	}
	if !utf8.Valid(p[2:]) {
		return errText
	}
	return nil
}
