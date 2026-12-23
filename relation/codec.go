package relation

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
)

var (
	relationRegExp = regexp.MustCompile(`^\[relation:([^;]+);cells:(.*?)]$`)
)

const invalidNameChars = "{}:;[]"

// EncodeSchema transfer relation struct to byte slice
func EncodeSchema(r Relation) ([]byte, error) {
	if len(r.Cols) == 0 {
		return nil, fmt.Errorf("invalid relation data")
	}

	var buffer bytes.Buffer
	fmt.Fprintf(&buffer, "[relation:%s;cells:", r.Name)

	for _, c := range r.Cols {
		fmt.Fprintf(&buffer, "{%s:%d}", c.Name, c.DataType)
	}

	buffer.WriteByte(']')
	return buffer.Bytes(), nil
}

// DecodeSchema transfer string to relation struct
func DecodeSchema(b []byte) (Relation, error) {
	matches := relationRegExp.FindSubmatch(b)
	if len(matches) == 0 {
		return Relation{}, fmt.Errorf("relation was not found")
	}

	if bytes.ContainsAny(matches[1], invalidNameChars) {
		return Relation{}, fmt.Errorf("invalid relation name: %q", matches[1])
	}

	cols := bytes.SplitAfter(matches[2], []byte("}"))
	if len(cols[len(cols)-1]) == 0 {
		cols = cols[:len(cols)-1]
	}

	if len(cols) == 0 {
		return Relation{}, fmt.Errorf("relation has no columns")
	}

	rel := Relation{
		Name: string(matches[1]),
		Cols: make([]Column, 0, len(cols)),
	}

	for _, c := range cols {
		mid := bytes.LastIndexByte(c, ':')

		if len(c) < 5 ||
			c[0] != '{' ||
			c[len(c)-1] != '}' ||
			mid <= 1 ||
			mid >= len(c)-2 {
			return Relation{}, fmt.Errorf("invalid column: %q", c)
		}

		cName := c[1:mid]
		if bytes.ContainsAny(cName, invalidNameChars) {
			return Relation{}, fmt.Errorf("invalid column name: %q", cName)
		}

		cDataType, err := strconv.Atoi(string(c[mid+1 : len(c)-1]))
		if err != nil {
			return Relation{}, fmt.Errorf("convert data type to int: %w", err)
		}

		if cDataType < int(TypeInteger) || cDataType > int(TypeBool) {
			return Relation{}, fmt.Errorf("invalid data type: %d", cDataType)
		}

		rel.Cols = append(rel.Cols, Column{
			Name:     string(cName),
			DataType: DataType(cDataType),
		})
	}

	return rel, nil
}

// EncodeData transfer relation struct columns to byte slice
//func EncodeData(r Relation) ([]byte, error) {
//	var buffer bytes.Buffer
//
//	for _, col := range r.Cols {
//
//	}
//
//	return nil, nil
//}
