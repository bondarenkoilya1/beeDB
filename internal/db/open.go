package db

import (
	"beeDB/catalog"
	"beeDB/storage"
	"fmt"
	"os"
)

// todo: maybe store relations in ram

func Open(path string) (*Database, error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}

	if err := storage.ValidateHeader(f); err != nil {
		f.Close()
		return nil, fmt.Errorf("validate header: %w", err)
	}

	relations, err := catalog.ListRelations(f)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("list relations: %w", err)
	}

	db := &Database{
		File:          f,
		RelationNames: make(map[string]struct{}, len(relations)),
	}

	for _, r := range relations {
		if _, exists := db.RelationNames[r.Name]; exists {
			f.Close()
			return nil, fmt.Errorf("duplicate relation: %s", r.Name)
		}

		db.RelationNames[r.Name] = struct{}{}
	}

	return db, nil
}

func (d *Database) Close() error {
	return d.File.Close()
}
