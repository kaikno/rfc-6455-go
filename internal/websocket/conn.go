package websocket

import (
	"bufio"
	"encoding/binary"
	"io"
	"unicode/utf8"
)

// Conn is used sequentially by one handler. After any error, call Close.
type Conn struct {
	socket io.Closer
	rw     *bufio.ReadWriter
}

// Close releases the transport after the message loop ends.
func (c *Conn) Close() error { return c.socket.Close() }

// ReadMessage handles control frames even between fragments (§§5.4–5.5).
func (c *Conn) ReadMessage() (byte, []byte, error) {
	var kind byte
	var data []byte
	for {
		f, err := readFrame(c.rw, kind != 0, maxMessage-len(data))
		if err != nil {
			return 0, nil, c.fail(err)
		}
		switch f.opcode {
		case ping:
			if err := c.writeFrame(pong, f.payload); err != nil {
				return 0, nil, err
			}
			continue
		case pong:
			continue
		case closeFrame:
			if err := validateClose(f.payload); err != nil {
				return 0, nil, c.fail(err)
			}
			// 1010 is specific to clients requesting extensions.
			if len(f.payload) >= 2 && binary.BigEndian.Uint16(f.payload) == 1010 {
				f.payload = nil
			}
			if err := c.writeFrame(closeFrame, f.payload); err != nil {
				return 0, nil, err
			}
			return 0, nil, ErrClosed
		case Text, Binary:
			kind = f.opcode
			data = f.payload
		case continuation:
			data = append(data, f.payload...)
		}
		if f.final {
			// A single code point may span multiple frames.
			if kind == Text && !utf8.Valid(data) {
				return 0, nil, c.fail(errText)
			}
			return kind, data, nil
		}
	}
}

func (c *Conn) fail(err error) error {
	if problem, ok := err.(*failure); ok {
		// Best effort only. Preserve the original protocol error.
		_ = c.writeFrame(closeFrame, binary.BigEndian.AppendUint16(nil, problem.code))
	}
	return err
}
