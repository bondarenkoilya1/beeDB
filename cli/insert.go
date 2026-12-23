package cli

import (
	shared "beeDB"
	"beeDB/catalog"
	"beeDB/relation"
	"fmt"
	"os"
)

// Binder completes semantic analysis
func Binder(f *os.File, incoming relation.InsertParams) ([]relation.Field, error) {
	if f == nil {
		return nil, shared.ErrInvalidFile
	}

	if len(incoming.Columns) != len(incoming.Values) {
		return nil, fmt.Errorf("invalid relation of columns to values: %d vs %d", len(incoming.Columns), len(incoming.Values))
	}

	relations, err := catalog.ListRelations(f)
	if err != nil {
		return nil, fmt.Errorf("list relations: %w", err)
	}

	for _, r := range relations {
		if r.Name == incoming.RelName {
			return bindFields(r, incoming)
		}
	}

	return nil, fmt.Errorf("relation not found: %s", incoming.RelName)
}

func bindFields(target relation.Relation, incoming relation.InsertParams) ([]relation.Field, error) {
	indexes := make(map[string]int, len(target.Cols))
	fields := make([]relation.Field, len(target.Cols))

	for i, col := range target.Cols {
		indexes[col.Name] = i
		fields[i].Name = col.Name
	}

	seen := make([]bool, len(target.Cols))

	for i, name := range incoming.Columns {
		idx, exists := indexes[name]
		if !exists {
			return nil, fmt.Errorf("column not found: %s", name)
		}

		if seen[idx] {
			return nil, fmt.Errorf("duplicate column: %s", name)
		}

		seen[idx] = true
		fields[idx].Value = incoming.Values[i]
	}

	return fields, nil
}
