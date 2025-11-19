// Package websocket implements the server side of an unextended RFC 6455 connection.
package websocket

import (
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

func hasToken(h http.Header, name, want string) bool {
	for _, line := range h.Values(name) {
		for _, token := range strings.Split(line, ",") {
			if strings.EqualFold(strings.TrimSpace(token), want) {
				return true
			}
		}
	}
	return false
}

// Upgrade checks the opening handshake before taking ownership of the socket (§4.2).
func Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	reject := func(status int, reason string) (*Conn, error) {
		http.Error(w, reason, status)
		return nil, errors.New(reason)
	}
	if r.Method != "GET" || r.ProtoMajor != 1 || r.ProtoMinor < 1 || r.Host == "" ||
		!hasToken(r.Header, "Upgrade", "websocket") || !hasToken(r.Header, "Connection", "upgrade") ||
		r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
		return reject(400, "expected an HTTP/1.1 WebSocket upgrade")
	}
	versions := r.Header.Values("Sec-WebSocket-Version")
	if len(versions) != 1 {
		return reject(400, "expected one WebSocket version")
	}
	if versions[0] != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		w.Header().Set("Upgrade", "websocket")
		w.Header().Set("Connection", "Upgrade")
		return reject(426, "unsupported WebSocket version")
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	nonce, err := base64.StdEncoding.Strict().DecodeString(key)
	if len(r.Header.Values("Sec-WebSocket-Key")) != 1 || err != nil || len(nonce) != 16 {
		return reject(400, "invalid WebSocket key")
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
