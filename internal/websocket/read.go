package websocket

import (
	"encoding/binary"
	"io"
)

// readFrame validates the header before allocating or waiting for the payload (§5.2).
func readFrame(r io.Reader, fragmented bool, remaining int) (frame, error) {
	var header [2]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return frame{}, err
	}
	f := frame{final: header[0]&0x80 != 0, opcode: header[0] & 15}
	n := uint64(header[1] & 127)
	if header[0]&0x70 != 0 || header[1]&0x80 == 0 {
		return f, errProtocol
	}
	switch f.opcode {
	case continuation, Text, Binary:
		if (f.opcode == continuation) != fragmented {
			return f, errProtocol
		}
	case closeFrame, ping, pong:
		if !f.final || n > 125 {
			return f, errProtocol
		}
	default:
		return f, errProtocol
	}
	switch n {
	case 126:
		var size uint16
		if err := binary.Read(r, binary.BigEndian, &size); err != nil {
			return f, err
		}
		n = uint64(size)
		if n < 126 {
			return f, errProtocol
		}
	case 127:
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return f, err
		}
		if n < 65536 || n>>63 != 0 {
			return f, errProtocol
		}
	}
	if f.opcode < 8 && n > uint64(remaining) {
		return f, errSize
	}
	var mask [4]byte
	if _, err := io.ReadFull(r, mask[:]); err != nil {
		return f, err
	}
	f.payload = make([]byte, n)
	if _, err := io.ReadFull(r, f.payload); err != nil {
		return f, err
	}
	for i := range f.payload {
		f.payload[i] ^= mask[i%4]
	}
	return f, nil
}
