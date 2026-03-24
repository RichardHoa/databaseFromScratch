package db0201

import (
	"encoding/binary"
	"errors"
	"fmt"
)

type CellType uint8

const (
	TypeI64 CellType = 1
	TypeStr CellType = 2
)

type Cell struct {
	Type CellType
	I64  int64
	Str  []byte
}

func (cell *Cell) Encode(toAppend []byte) []byte {
	switch cell.Type {
	case TypeI64:
		data := make([]byte, 8)
		binary.LittleEndian.PutUint64(data, uint64(cell.I64))
		toAppend = append(toAppend, data...)
	case TypeStr:
		data := make([]byte, 4+len(cell.Str))
		binary.LittleEndian.PutUint32(data, uint32(len(cell.Str)))
		copy(data[4:], cell.Str)
		toAppend = append(toAppend, data...)

	default:
		panic(fmt.Sprintf("Unrecognized cell type: %v", cell.Type))
	}

	return toAppend
}

func (cell *Cell) Decode(data []byte) (rest []byte, err error) {
	switch cell.Type {
	case TypeI64:
		if len(data) < 8 {
			return nil, errors.New(
				fmt.Sprintf("Do not have enough data for TypeI64, need at least 8 bytes, currently have %v bytes", len(data)),
			)
		}

		cell.I64 = int64(binary.LittleEndian.Uint64(data))
		rest = data[8:]
	case TypeStr:
		if len(data) < 4 {
			return nil, errors.New(
				fmt.Sprintf("Do not have enough data for TypeStr, need at least 4 bytes, currently have %v bytes", len(data)),
			)
		}

		strLength := int(binary.LittleEndian.Uint32(data))
		if strLength < 0 {
			return nil, errors.New("TypeStr strLength cannot be negative")

		}

		cell.Str = make([]byte, strLength)
		numsCopied := copy(cell.Str, data[4:4+strLength])
		if numsCopied != strLength {
			return nil, errors.New(
				fmt.Sprintf("Do not have enough data for TypeStr, header indicate string is %v bytes, but can only copy %v bytes", strLength, numsCopied),
			)
		}
		rest = data[4+strLength:]
	}

	return rest, nil

}

// QzBQWVJJOUhU https://trialofcode.org/
