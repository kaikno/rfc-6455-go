package websocket

import (
	"encoding/binary"
	"io"
)

// readFrame validates the header before allocating or waiting for the payload (§5.2).
func readFrame(r io.Reader) (frame, error) {
	var header [2]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return frame{}, err
	}
	f := frame{final: header[0]&0x80 != 0, opcode: header[0] & 15}
	n := uint64(header[1] & 127)
	if header[0]&0x70 != 0 || header[1]&0x80 == 0 {
		return f, errProtocol
	}
	if !f.final || (f.opcode != Text && f.opcode != Binary) {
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
	if n > maxMessage {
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
