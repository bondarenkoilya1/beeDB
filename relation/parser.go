package relation

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	identifier      = `[a-z_][a-z0-9_]*`
	identifierGroup = `(` + identifier + `)`
	listGroup       = `\(([^)]+)\)`
	wordGroup       = `([a-z]+)`
)

var (
	createRelationRegExp = regexp.MustCompile(
		`(?i)^CREATE\s+RELATION\s+` +
			identifierGroup + `\s*` +
			listGroup + `;$`,
	)

	columnRegExp = regexp.MustCompile(
		`(?i)^` + identifierGroup + `\s+` + wordGroup + `$`,
	)

	insertRegExp = regexp.MustCompile(
		`(?i)^INSERT\s+INTO\s+` +
			identifierGroup + `\s*` +
			listGroup + `\s+VALUES\s*` +
			listGroup + `;$`,
	)
)

type Field struct {
	Name  string
	Value string
}

func ParseInsert(s string) error {
	matches := insertRegExp.FindStringSubmatch(s)

	relName := matches[1]
	cols := strings.Split(matches[2], ",")
	values := strings.Split(matches[3], ",")

	if len(cols) != len(values) {
		return fmt.Errorf("invalid relation of columns to values: %d vs %d", len(cols), len(values))
	}

	// todo: somehow i get this from r.Cols listing
	order := strings.Split("name,age,sex", ",")
	for i := range cols {
		cols[i] = strings.TrimSpace(cols[i])
		values[i] = strings.TrimSpace(values[i])
	}

	fields := make([]Field, len(order))

	for newIdx, cName := range order {
		prevIdx := slices.Index(cols, cName)
		if prevIdx == -1 {
			continue
		}

		fields[newIdx] = Field{cName, values[prevIdx]}
	}

	var sb strings.Builder
	for _, f := range fields {
		sb.WriteByte('[')
		sb.WriteString(f.Value)
		sb.WriteByte(']')
	}

	//tuple := `[` + cols[i] + `]` + `[` + values[i] + `]`
	//sb.WriteString(tuple)
	println(relName)
	println(sb.String())

	return nil
}

func ParseCreateRelation(s string) (Relation, error) {
	matches := createRelationRegExp.FindStringSubmatch(strings.TrimSpace(s))
	if matches == nil {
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
