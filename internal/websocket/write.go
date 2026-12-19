package websocket

import (
	"encoding/binary"
	"unicode/utf8"
)

// WriteMessage sends one complete unmasked server message.
func (c *Conn) WriteMessage(kind byte, p []byte) error {
	if kind != Text && kind != Binary {
		return errProtocol
	}
	if len(p) > maxMessage {
		return errSize
	}
	if kind == Text && !utf8.Valid(p) {
		return errText
	}
	return c.writeFrame(kind, p)
}

func (c *Conn) writeFrame(op byte, p []byte) error {
	header := []byte{0x80 | op}
	switch n := len(p); {
	case n <= 125:
		header = append(header, byte(n))
	case n <= 65535:
		header = binary.BigEndian.AppendUint16(append(header, 126), uint16(n))
	default:
		header = binary.BigEndian.AppendUint64(append(header, 127), uint64(n))
	}
	if _, err := c.rw.Write(header); err != nil {
		return err
	}
	if _, err := c.rw.Write(p); err != nil {
		return err
	}
	return c.rw.Flush()
}
