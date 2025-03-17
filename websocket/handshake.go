package websocket

import (
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"strings"
)

const (
	GlobalUniqueIdentifier = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	SecureHeaderKey        = "Sec-WebSocket-Key"
)

func (ws *Websocket) Handshake() error {
	err := ws.validateHeaders()

	if err != nil {
		return err
	}

	secureWebSocketKey := ws.header.Get(SecureHeaderKey)
	hash := createAcceptHash(secureWebSocketKey)
	return ws.write([]byte(createHandshakeResponse(hash)))
}

// Validates the headers from the client request
// https://www.rfc-editor.org/rfc/rfc6455#section-4.2.1
func (ws *Websocket) validateHeaders() error {
	upgrade := ws.header.Get("Upgrade")
	if strings.ToLower(upgrade) != "websocket" {
		return fmt.Errorf("Invalid Upgrade header: expected 'websocket', got '%s'", upgrade)
	}

	connection := ws.header.Get("Connection")
	if !strings.Contains(strings.ToLower(connection), "upgrade") {
		return fmt.Errorf("Invalid Connection header: expected 'upgrade', got '%s'", connection)
	}

	secureWebSocketKey := ws.header.Get(SecureHeaderKey)
	if secureWebSocketKey == "" {
		return fmt.Errorf("Missing required header: %s", SecureHeaderKey)
	}

	return nil
}

// Generates the "Sec-WebSocket-Accept" value for the WebSocket handshake.
// It combines the client "Sec-WebSocket-Key" with a GUID, hashes it using SHA-1,
// and returns the base64-encoded result
// https://www.rfc-editor.org/rfc/rfc6455#section-1.3
func createAcceptHash(key string) string {
	hash := sha1.New()
	hash.Write([]byte(key))
	hash.Write([]byte(GlobalUniqueIdentifier))

	return base64.StdEncoding.EncodeToString(hash.Sum(nil))
}

// Create handshake response from the server
// https://www.rfc-editor.org/rfc/rfc6455#section-1.2
func createHandshakeResponse(hash string) string {
	return fmt.Sprintf(
		"HTTP/1.1 101 Switching Protocols\r\n"+
			"Upgrade: WebSocket\r\n"+
			"Connection: Upgrade\r\n"+
			"Sec-WebSocket-Accept: %s\r\n\r\n", hash)
}
