package websocket

import (
	"bytes"
	"encoding/binary"
)

// Frame represents a WebSocket frame as defined in RFC 6455
// A WebSocket frame is a unit of data that is sent over a WebSocket connection
// https://www.rfc-editor.org/rfc/rfc6455#section-5.2
type Frame struct {
	// Indicates wether this is the final fragment of the payload
	// or if the payload is split into multiple frames
	IsFragment bool
	// Defines the interpretation of the "Payload data"
	// e.g if it's a text, binary or control frame
	Opcode   byte
	Reserved byte
	// Indicates if the "Payload data" is masked
	IsMasked bool
	// Length of the "Payload data"
	Length  uint64
	Payload []byte
}

// Checks if the current frame is a control frame.
// Control frames have opcodes starting with 0x08, like "Close" and "Ping".
func (f *Frame) IsControl() bool {
	return f.Opcode&0x08 == 0x08
}

// Checks if the frame has an invalid or reserved opcode.
// Reserved opcodes are from 3 to 7, or any opcode greater than 10.
// These opcodes are either not defined or reserved for future use.
func (f *Frame) HasReservedOpcode() bool {
	return f.Opcode > 10 || (f.Opcode >= 3 && f.Opcode <= 7)
}

func (f *Frame) CloseCode() uint16 {
	var code uint16
	// Reads the first 2 bytes of the Payload and converts
	// them to a 16-bit unsigned integer in big-endian order
	binary.Read(bytes.NewReader(f.Payload), binary.BigEndian, &code)
	return code
}
