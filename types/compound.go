package types

import "bytes"

type Compound struct {
	Values []TraciValue
}

func (c *Compound) Encode(buf *bytes.Buffer) {
	for _, v := range c.Values {
		v.Encode(buf)
	}
}
