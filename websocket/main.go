package websocket

import (
	"bufio"
	"net/http"
)

type Connection interface {
	Close() error
}

type Websocket struct {
	// The hijacked HTTP connection from net/http
	connection Connection
	// The buffer used to read and write data to the connection
	buffer *bufio.ReadWriter
	// The HTTP headers from the client request
	header http.Header
	// The status code to send when closing the connection
	status uint16
}
