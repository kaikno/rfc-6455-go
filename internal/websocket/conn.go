package websocket

import (
	"bufio"

	"io"
)

// Conn is used sequentially by one handler. After any error, call Close.
type Conn struct {
	socket io.Closer
	rw     *bufio.ReadWriter
}

// Close releases the transport after the message loop ends.
func (c *Conn) Close() error { return c.socket.Close() }

func (c *Conn) ReadMessage() (byte, []byte, error) {
	f, err := readFrame(c.rw)
	return f.opcode, f.payload, err
}
