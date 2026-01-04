// ==============================
// client/conn.go
// ==============================
package client

import (
	"encoding/binary"
	"net"
)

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

func (c *Client) ReadResponse() ([]byte, error) {
	header := make([]byte, 4)
	if _, err := c.Conn.Read(header); err != nil {
		return nil, err
	}
	length := int(binary.BigEndian.Uint32(header))
	body := make([]byte, length)
	offset := 0
	for offset < length {
		n, err := c.Conn.Read(body[offset:])
		if err != nil {
			return nil, err
		}
		offset += n
	}
	return body, nil
}
