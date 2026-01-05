// ==============================
// client/conn.go
// ==============================
package client

import (
	"encoding/binary"
	"errors"
	"net"
)

type TraCIResult struct {
	Length     int
	Identifier byte
	Response   []byte
}

type Client struct {
	Conn net.Conn
}

func NewClient(addr string) (*Client, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	return &Client{Conn: conn}, nil
}

func (c *Client) Close() error {
	return c.Conn.Close()
}

func (c *Client) ReadResponse() ([]*TraCIResult, error) {
	return ReadTraCIResponse(c.Conn)
}

func HandleResponse(response []byte) ([]*TraCIResult, error) {
	defer func() {
		if recover() != nil {
			// 对齐 C# 的 IndexOutOfRangeException -> null
		}
	}()

	if len(response) < 4 {
		return nil, nil
	}

	totLength := int(binary.BigEndian.Uint32(response[:4]))
	i := 4

	results := make([]*TraCIResult, 0)

	for i < totLength {
		tr := &TraCIResult{}
		j := 0

		if i+j >= len(response) {
			break
		}

		length := int(response[i+j])
		j++

		tr.Length = length - 2 // msg - length - id

		// extended length
		if length == 0 {
			if i+j+3 < totLength {
				length = int(binary.BigEndian.Uint32(response[i+j : i+j+4]))
				tr.Length = length - 6 // msg - length - int32len - id
				j += 4
			} else {
				break
			}
		}

		tr.Identifier = response[i+j]
		j++

		// CMD_SIMSTEP 特殊处理
		if tr.Identifier == CMD_SIMSTEP &&
			totLength == len(response) &&
			length+8 != len(response) {

			subCount := int(binary.BigEndian.Uint32(response[i+length : i+length+4]))
			length += 5

			for n := 0; n < subCount; n++ {
				offset := i + length
				subRespLen := int(binary.BigEndian.Uint32(response[offset : offset+4]))
				offset += 4
				length += subRespLen

				identifier := response[offset]
				if identifier>>4 == 0x09 {
					length++
				}
			}

			length--
			tr.Length = length
		}

		cmd := make([]byte, 0, tr.Length)
		for j < length {
			cmd = append(cmd, response[i+j])
			j++
		}

		tr.Response = cmd
		i += j
		results = append(results, tr)
	}

	if len(results) == 0 {
		return nil, nil
	}

	return results, nil
}

func ReadTraCIResponse(conn net.Conn) ([]*TraCIResult, error) {
	buf := make([]byte, 32768*10)

	bytesRead, err := conn.Read(buf)
	if err != nil {
		return nil, err
	}
	if bytesRead == 0 {
		return nil, errors.New("connection closed")
	}

	if bytesRead < 4 {
		return nil, errors.New("invalid TraCI response")
	}

	totLength := int(binary.BigEndian.Uint32(buf[:4]))

	response := make([]byte, 0, totLength)
	response = append(response, buf[:bytesRead]...)

	for len(response) < totLength {
		n, err := conn.Read(buf)
		if err != nil {
			return nil, err
		}
		response = append(response, buf[:n]...)
	}

	return HandleResponse(response)
}
