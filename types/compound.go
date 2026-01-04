package types

import (
	"bytes"
	"encoding/binary"
)

type TraCICommand struct {
	Identifier byte
	Contents   []byte
}

type Compound struct {
	Values []TraciValue
}

func (c *Compound) Encode(buf *bytes.Buffer) {
	for _, v := range c.Values {
		v.Encode(buf)
	}
}

func GetMessagesBytes(commands []TraCICommand) []byte {
	var cMessages [][]byte

	for _, c := range commands {
		var cMessage []byte

		if c.Contents == nil {
			// no contents: only length self and id => 2
			cMessage = append(cMessage, 2)
		} else if len(c.Contents)+2 <= 255 {
			cMessage = append(cMessage, byte(len(c.Contents)+2))
		} else {
			// long message format
			cMessage = append(cMessage, 0)

			// C#: BitConverter.GetBytes(c.Contents.Length + 6).Reverse()
			lenBytes := make([]byte, 4)
			binary.BigEndian.PutUint32(lenBytes, uint32(len(c.Contents)+6))
			cMessage = append(cMessage, lenBytes...)
		}

		// command id
		cMessage = append(cMessage, c.Identifier)

		// contents
		if c.Contents != nil {
			cMessage = append(cMessage, c.Contents...)
		}

		cMessages = append(cMessages, cMessage)
	}

	// total length = all command bytes + 4
	totalLength := 4
	for _, m := range cMessages {
		totalLength += len(m)
	}

	// build final message
	totalMessage := make([]byte, 0, totalLength)

	lenBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBytes, uint32(totalLength))
	totalMessage = append(totalMessage, lenBytes...)

	for _, m := range cMessages {
		totalMessage = append(totalMessage, m...)
	}

	return totalMessage
}
