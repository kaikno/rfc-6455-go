package websocket

import (
	"bufio"
	"encoding/binary"
	"io"
)

// Conn is used sequentially by one handler. After any error, call Close.
type Conn struct {
	socket io.Closer
	rw     *bufio.ReadWriter
}

// Close releases the transport after the message loop ends.
func (c *Conn) Close() error { return c.socket.Close() }

// ReadMessage handles control frames (§§5.4–5.5).
func (c *Conn) ReadMessage() (byte, []byte, error) {

	for {
		f, err := readFrame(c.rw)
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
			if err := c.writeFrame(closeFrame, f.payload); err != nil {
				return 0, nil, err
			}
			return 0, nil, ErrClosed
		case Text, Binary:
			return f.opcode, f.payload, nil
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
