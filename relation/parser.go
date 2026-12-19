package relation

import (
	"fmt"
	"strings"
)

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
		columnMatches := columnRegExp.FindStringSubmatch(strings.TrimSpace(col))
		if columnMatches == nil || len(columnMatches) != 2 {
			return Relation{}, fmt.Errorf("invalid column syntax: %q", col)
		}

		name := strings.ToLower(columnMatches[1])
		if _, exists := names[name]; exists {
			return Relation{}, fmt.Errorf("duplicate column: %q", name)
		}
		names[name] = struct{}{}

		dt, err := parseDataType(columnMatches[2])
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
