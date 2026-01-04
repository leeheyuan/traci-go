package types

import "bytes"

type TraciValue interface {
	Encode(buf *bytes.Buffer)
}

type StringValue string

func (v StringValue) Encode(buf *bytes.Buffer) {
	buf.WriteString(string(v))
}
