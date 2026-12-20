package relation

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	createRelationRegExp = regexp.MustCompile(`(?i)^CREATE RELATION ([a-z_][a-z0-9_]*) \(([^()]+)\);$`)
	columnRegExp         = regexp.MustCompile(`(?i)^([a-z_][a-z0-9_]*) (INTEGER|TEXT|BOOL)$`) // exactly one
)

func ParseCreateRelation(s string) (Relation, error) {
	matches := createRelationRegExp.FindStringSubmatch(s)
	if len(matches) < 3 {
		return Relation{}, ErrInvalidSyntax
	}

	expectedCols := strings.Count(matches[2], ",") + 1
	r := Relation{
		Name: strings.ToLower(matches[1]),
		Cols: make([]Column, 0, expectedCols),
	}

	names := make(map[string]struct{}, expectedCols)
	cols := strings.SplitSeq(matches[2], ",")
	for col := range cols {
		parsed, err := parseColumn(col)
		if err != nil {
			return Relation{}, fmt.Errorf("column %q: %w", col, err)
		}

		if _, exists := names[parsed.Name]; exists {
			return Relation{}, fmt.Errorf("duplicate column: %q", parsed.Name)
		}
		names[parsed.Name] = struct{}{}

		r.Cols = append(r.Cols, parsed)
	}

	return r, nil
}

func parseColumn(s string) (Column, error) {
	columnMatches := columnRegExp.FindStringSubmatch(strings.TrimSpace(s))
	if len(columnMatches) != 3 {
		return Column{}, ErrInvalidSyntax
	}

	name := strings.ToLower(columnMatches[1])
	dt, err := parseDataType(columnMatches[2])
	if err != nil {
		return Column{}, err
	}

	return Column{Name: name, DataType: dt}, nil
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
		return 0, ErrInvalidDataType
	}
}
