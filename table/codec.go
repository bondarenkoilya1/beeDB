package table

import (
	"bytes"
	"fmt"
	"strconv"
)

// Legacy on-disk tag for databases written before the SQL parser switch.
const legacyTag = "\x5b\x72\x65\x6c\x61\x74\x69\x6f\x6e\x3a"

const schemaTag = "[table:"

const invalidNameChars = "{}:;[]"

// EncodeSchema serializes a table definition for the system catalog.
func EncodeSchema(r Table) ([]byte, error) {
	if len(r.Cols) == 0 {
		return nil, fmt.Errorf("invalid table data")
	}

	var buffer bytes.Buffer
	fmt.Fprintf(&buffer, schemaTag+"%s;cells:", r.Name)

	for _, c := range r.Cols {
		fmt.Fprintf(&buffer, "{%s:%d}", c.Name, c.DataType)
	}

	buffer.WriteByte(']')
	return buffer.Bytes(), nil
}

// DecodeSchema reads current and legacy catalog records.
func DecodeSchema(b []byte) (Table, error) {
	body, ok := bytes.CutPrefix(b, []byte(schemaTag))
	if !ok {
		body, ok = bytes.CutPrefix(b, []byte(legacyTag))
	}
	if !ok || len(body) == 0 || body[len(body)-1] != ']' {
		return Table{}, fmt.Errorf("invalid table schema")
	}
	name, cells, ok := bytes.Cut(body[:len(body)-1], []byte(";cells:"))
	if !ok || len(name) == 0 {
		return Table{}, fmt.Errorf("invalid table schema")
	}
	if bytes.ContainsAny(name, invalidNameChars) {
		return Table{}, fmt.Errorf("invalid table name: %q", name)
	}

	cols := bytes.SplitAfter(cells, []byte("}"))
	if len(cols[len(cols)-1]) == 0 {
		cols = cols[:len(cols)-1]
	}

	if len(cols) == 0 {
		return Table{}, fmt.Errorf("table has no columns")
	}

	schema := Table{
		Name: string(name),
		Cols: make([]Column, 0, len(cols)),
	}

	for _, c := range cols {
		mid := bytes.LastIndexByte(c, ':')

		if len(c) < 5 ||
			c[0] != '{' ||
			c[len(c)-1] != '}' ||
			mid <= 1 ||
			mid >= len(c)-2 {
			return Table{}, fmt.Errorf("invalid column: %q", c)
		}

		cName := c[1:mid]
		if bytes.ContainsAny(cName, invalidNameChars) {
			return Table{}, fmt.Errorf("invalid column name: %q", cName)
		}

		cDataType, err := strconv.Atoi(string(c[mid+1 : len(c)-1]))
		if err != nil {
			return Table{}, fmt.Errorf("convert data type to int: %w", err)
		}

		if cDataType < int(TypeInteger) || cDataType > int(TypeBool) {
			return Table{}, fmt.Errorf("invalid data type: %d", cDataType)
		}

		schema.Cols = append(schema.Cols, Column{
			Name:     string(cName),
			DataType: DataType(cDataType),
		})
	}

	return schema, nil
}
