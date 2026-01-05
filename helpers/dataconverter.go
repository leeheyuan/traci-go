package helpers

import (
	"encoding/binary"
	"math"
)

func GetTraCIBytesFromDouble(d float64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, math.Float64bits(d))
	return buf
}
