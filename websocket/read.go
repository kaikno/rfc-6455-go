package websocket

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"unicode/utf8"
)

var closeCodes = map[int]string{
	1000: "NormalError",
	1001: "GoingAwayError",
	1002: "ProtocolError",
	1003: "UnknownType",
	1007: "TypeError",
	1008: "PolicyError",
	1009: "MessageTooLargeError",
	1010: "ExtensionError",
	1011: "UnexpectedError",
}

const (
	BufferSize = 4096
)

// Read data from the websocket connection
// https://www.rfc-editor.org/rfc/rfc6455#section-5.2
func (ws *Websocket) read(size int) ([]byte, error) {
	var data []byte

	// Continuously read from the buffer until it has read the specified amount of data
	for len(data) < size {
		chunkSize := BufferSize
		remaining := size - len(data)

		// If the remaining data to read is less than the default
		// buffer size, it adjust the chunk size
		if chunkSize > remaining {
			chunkSize = remaining
		}

		// Create a temporary slice to hold the chunk of data being read
		temp := make([]byte, chunkSize)
		n, err := ws.buffer.Read(temp)

		if err != nil && err != io.EOF {
			return nil, err
		}

		// Append the data read to the main data slice
		data = append(data, temp[:n]...)
	}

	return data, nil
}

func (ws *Websocket) validate(fr *Frame) error {
	if !fr.IsMasked {
		ws.status = 1002
		return errors.New("protocol error: unmasked client frame")
	}

	if fr.IsControl() && (fr.Length > 125 || fr.IsFragment) {
		ws.status = 1002
		return errors.New("protocol error: all control frames MUST have a payload length of 125 bytes or less and MUST NOT be fragmented")
	}

	if fr.HasReservedOpcode() {
		ws.status = 1002
		return errors.New("protocol error: opcode " + fmt.Sprintf("%x", fr.Opcode) + " is reserved")
	}

	if fr.Reserved > 0 {
		ws.status = 1002
		return errors.New("protocol error: RSV " + fmt.Sprintf("%x", fr.Reserved) + " is reserved")
	}

	if fr.Opcode == 1 && !fr.IsFragment && !utf8.Valid(fr.Payload) {
		ws.status = 1007
		return errors.New("wrong code: invalid UTF-8 text message ")
	}

	if fr.Opcode == 8 {
		if fr.Length >= 2 {
			code := binary.BigEndian.Uint16(fr.Payload[:2])
			reason := utf8.Valid(fr.Payload[2:])

			if code >= 5000 || (code < 3000 && closeCodes[int(code)] == "") {
				ws.status = 1002
				return errors.New(closeCodes[1002] + " Wrong Code")
			}

			if fr.Length > 2 && !reason {
				ws.status = 1007
				return errors.New(closeCodes[1007] + " invalid UTF-8 reason message")
			}
		} else if fr.Length != 0 {
			ws.status = 1002
			return errors.New(closeCodes[1002] + " Wrong Code")
		}
	}
	return nil
}

func (ws *Websocket) ReadFrame() (Frame, error) {
	frame := Frame{}
	// Read first two bytes of the frame
	head, err := ws.read(2)

	if err != nil {
		return frame, err
	}

	// Parse first bit of first byte to determine if this is the final fragment
	frame.IsFragment = (head[0] & 0x80) == 0x00
	// Parse last four bits of first byte to determine the opcode
	frame.Opcode = head[0] & 0x0F
	// Parse first three bits of first byte to determine if the frame is reserved
	frame.Reserved = (head[0] & 0x70)
	// Parse first bit of second byte to determine if the payload is masked
	frame.IsMasked = (head[1] & 0x80) == 0x80

	// The second byte also gives us the length of the payload
	var length uint64
	length = uint64(head[1] & 0x7F)

	// If the length is 126, the next two bytes give the length of the payload
	if length == 126 {
		data, err := ws.read(2)

		if err != nil {
			return frame, err
		}

		length = uint64(binary.BigEndian.Uint16(data))
		// If the length is 127, the next eight bytes give the length of the payload
	} else if length == 127 {
		data, err := ws.read(8)

		if err != nil {
			return frame, err
		}

		length = uint64(binary.BigEndian.Uint64(data))
	}

	// If the payload is masked, the next four bytes are the mask
	mask, err := ws.read(4)
	if err != nil {
		return frame, err
	}

	frame.Length = length

	payload, err := ws.read(int(length))
	if err != nil {
		return frame, err
	}

	frame.Payload = processPayloadMask(payload, mask)
	err = ws.validate(&frame)
	return frame, err
}

// Unmask the payload using the mask provided in the frame
// https://www.rfc-editor.org/rfc/rfc6455#section-5.3
func processPayloadMask(payload, mask []byte) []byte {
	for i := range payload {
		payload[i] ^= mask[i%4]
	}
	return payload
}

func (ws *Websocket) Close() error {
	frame := Frame{}
	frame.Opcode = 8
	frame.Length = 2
	frame.Payload = make([]byte, 2)

	binary.BigEndian.PutUint16(frame.Payload, ws.status)

	if err := ws.Send(frame); err != nil {
		return err
	}

	return ws.connection.Close()
}

func CreateConnection(w http.ResponseWriter, req *http.Request) (*Websocket, error) {
	// Hijack the connection from the webserver so we can read and write raw data
	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("Webserver doesn't support http hijacking")
	}

	conn, bufrw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}

	return &Websocket{conn, bufrw, req.Header, 1000}, nil
}
