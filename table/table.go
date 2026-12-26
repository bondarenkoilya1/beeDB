package table

import (
	"errors"
	"strings"
)

type DataType uint8

const (
	TypeInteger DataType = iota
	TypeText
	TypeBool
)

type Column struct {
	Name     string
	DataType DataType
}

type Table struct {
	Name string
	Cols []Column
}

var ErrInvalidDataType = errors.New("invalid data type")

func ParseDataType(s string) (DataType, error) {
	s = strings.ToLower(s)

	switch s {
	case "integer":
		return TypeInteger, nil
	case "text":
		return TypeText, nil
	case "bool":
		return TypeBool, nil
	default:
		return 0, ErrInvalidDataType
	}
}

func (dt DataType) String() string {
	switch dt {
	case TypeInteger:
		return "integer"
	case TypeText:
		return "text"
	case TypeBool:
		return "bool"
	default:
		return "unknown"
	}
}
