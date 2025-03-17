package websocket

import (
	"encoding/binary"
)

const (
	finBit         = 0x80 // FIN bit (indicates the final fragment)
	maskBit        = 0x80 // Mask bit (not used in this function)
	opcodeMask     = 0x0F // Mask to extract the opcode
	lengthShort    = 125  // Maximum length for a 7-bit payload length
	lengthMedium   = 126  // Indicator for 16-bit payload length
	lengthLong     = 127  // Indicator for 64-bit payload length
	mediumLenBytes = 2    // Bytes required for 16-bit length
	longLenBytes   = 8    // Bytes required for 64-bit length
)

func (ws *Websocket) Send(fr Frame) error {
	data := make([]byte, 2)

	// Set FIN bit and opcode
	data[0] = finBit | fr.Opcode
	if fr.IsFragment {
		data[0] &^= finBit
	}

	switch {
	case fr.Length <= lengthShort:
		data[1] = byte(fr.Length)
		data = append(data, fr.Payload...)

	case fr.Length > lengthShort && fr.Length < 1<<16:
		data[1] = lengthMedium
		size := make([]byte, mediumLenBytes)
		binary.BigEndian.PutUint16(size, uint16(fr.Length))
		data = append(data, size...)
		data = append(data, fr.Payload...)

	case fr.Length >= 1<<16:
		data[1] = lengthLong
		size := make([]byte, longLenBytes)
		binary.BigEndian.PutUint64(size, fr.Length)
		data = append(data, size...)
		data = append(data, fr.Payload...)
	}

	return ws.write(data)
}

func (ws *Websocket) write(data []byte) error {
	_, err := ws.buffer.Write(data)
	if err != nil {
		return err
	}

	return ws.buffer.Flush()
}
