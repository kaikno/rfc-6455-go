// Package websocket implements the server side of an unextended RFC 6455 connection.
package websocket

import (
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
)

func Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	reject := func(status int, reason string) (*Conn, error) {
		http.Error(w, reason, status)
		return nil, errors.New(reason)
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if r.Header.Get("Upgrade") != "websocket" || key == "" {
		return reject(400, "expected websocket upgrade")
	}
	socket, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return reject(500, "could not upgrade connection")
	}
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	_, err = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(sum[:]))
	if err == nil {
		err = rw.Flush()
	}
	if err != nil {
		socket.Close()
		return nil, err
	}
	return &Conn{socket: socket, rw: rw}, nil
}
