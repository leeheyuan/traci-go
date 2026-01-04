// ==============================
// client/packet.go
// ==============================
package client

import (
	"bytes"
	"encoding/binary"
)

func BuildCommand(cmd byte, payload []byte) []byte {
	buf := bytes.NewBuffer(nil)

	// command length includes cmd byte
	if payload == nil {
		// no payload: length = 2
		buf.WriteByte(2)
	} else if len(payload)+2 <= 255 {
		buf.WriteByte(byte(len(payload) + 2))
	} else {
		// long format
		buf.WriteByte(0)
		binary.Write(buf, binary.BigEndian, int32(len(payload)+6))
	}

	// command id
	buf.WriteByte(cmd)

	// payload
	if payload != nil {
		buf.Write(payload)
	}

	return buf.Bytes()
}

func BuildMessage(commands ...[]byte) []byte {
	totalLen := 4
	for _, c := range commands {
		totalLen += len(c)
	}

	buf := bytes.NewBuffer(nil)
	binary.Write(buf, binary.BigEndian, int32(totalLen))

	for _, c := range commands {
		buf.Write(c)
	}

	return buf.Bytes()
}

func WriteString(buf *bytes.Buffer, s string) {
	binary.Write(buf, binary.BigEndian, TYPE_STRING)
	binary.Write(buf, binary.BigEndian, int32(len(s)))
	buf.WriteString(s)
}

func WriteInt(buf *bytes.Buffer, v int32) {
	binary.Write(buf, binary.BigEndian, TYPE_INTEGER)
	binary.Write(buf, binary.BigEndian, v)
}

func WriteDouble(buf *bytes.Buffer, v float64) {
	binary.Write(buf, binary.BigEndian, TYPE_DOUBLE)
	binary.Write(buf, binary.BigEndian, v)
}

// =========
