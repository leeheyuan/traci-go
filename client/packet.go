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
	binary.Write(buf, binary.BigEndian, int32(len(payload)+2))
	buf.WriteByte(cmd)
	buf.Write(payload)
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
