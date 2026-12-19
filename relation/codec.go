package relation

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	relationRegExp       = regexp.MustCompile(`^\[relation:([^;]+);cells:(.*?)]$`)
	createRelationRegExp = regexp.MustCompile(`(?i)^CREATE RELATION ([a-z_][a-z0-9_]*) \(([^()]+)\);$`)
	columnRegExp         = regexp.MustCompile(`(?i)^([a-z_][a-z0-9_]*) (INTEGER|TEXT|BOOL)$`) // exactly one
)

// Encode transfer relation struct to byte slice
func Encode(r Relation) ([]byte, error) {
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

// Decode transfer string to relation struct
func Decode(s string) (Relation, error) {
	matches := relationRegExp.FindStringSubmatch(s)
	if len(matches) == 0 {
		return Relation{}, fmt.Errorf("relation was not found")
	}

	if strings.ContainsAny(matches[1], "{}:;[]") {
		return Relation{}, fmt.Errorf("invalid relation name: %q", matches[1])
	}

	cols := strings.SplitAfter(matches[2], "}")
	if cols[len(cols)-1] == "" {
		cols = cols[:len(cols)-1]
	}

	if len(cols) == 0 {
		return Relation{}, fmt.Errorf("relation has no columns")
	}

	rel := Relation{
		Name: matches[1],
		Cols: make([]Column, 0, len(cols)),
	}

	for _, c := range cols {
		mid := strings.LastIndex(c, ":")
		if !strings.HasPrefix(c, "{") ||
			!strings.HasSuffix(c, "}") ||
			mid <= 1 ||
			mid >= len(c)-2 {
			return Relation{}, fmt.Errorf("invalid column: %q", c)
		}

		cName := c[1:mid]
		if strings.ContainsAny(cName, "{}:;[]") {
			return Relation{}, fmt.Errorf("invalid column name: %q", cName)
		}

		cDataType, err := strconv.Atoi(c[mid+1 : len(c)-1])
		if err != nil {
			return Relation{}, fmt.Errorf("convert data type to int: %w", err)
		}

		if cDataType < int(TypeInteger) || cDataType > int(TypeBool) {
			return Relation{}, fmt.Errorf("invalid data type: %d", cDataType)
		}

		rel.Cols = append(rel.Cols, Column{
			Name:     cName,
			DataType: DataType(cDataType),
		})
	}

	return rel, nil
}

// TODO: validate with columnRegExp

func ParseCreateRelation(s string) (Relation, error) {
	wrapperMatches := createRelationRegExp.FindStringSubmatch(s)
	if len(wrapperMatches) < 3 {
		return Relation{}, fmt.Errorf("invalid create relation syntax: %q", s)
	}

	expectedCols := strings.Count(wrapperMatches[2], ",") + 1
	r := Relation{
		Name: strings.ToLower(wrapperMatches[1]),
		Cols: make([]Column, 0, expectedCols),
	}

	names := make(map[string]struct{}, expectedCols)
	cols := strings.SplitSeq(wrapperMatches[2], ",")
	for col := range cols {
		fields := strings.Fields(col)
		// avoid > 3 is temporarily decision
		if len(fields) != 2 {
			return Relation{}, fmt.Errorf("invalid column syntax: %q", col)
		}

		name := strings.ToLower(fields[0])
		if _, exists := names[name]; exists {
			return Relation{}, fmt.Errorf("duplicate column: %q", name)
		}
		names[name] = struct{}{}

		dt, err := parseDataType(fields[1])
		if err != nil {
			return Relation{}, fmt.Errorf("column %q: %w", name, err)
		}

		r.Cols = append(r.Cols, Column{
			Name:     name,
			DataType: dt,
		})
	}

	return r, nil
}

func parseDataType(s string) (DataType, error) {
	s = strings.ToLower(s)

	switch s {
	case "integer":
		return TypeInteger, nil
	case "text":
		return TypeText, nil
	case "bool":
		return TypeBool, nil
	default:
		return 0, fmt.Errorf("invalid data type: %q", s)
	}
}
