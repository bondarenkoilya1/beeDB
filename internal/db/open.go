package db

import (
	"beeDB/catalog"
	"beeDB/storage"
	"fmt"
	"os"
)

func Open(path string) (*Database, error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}

	// Ownership passes to the caller only after the entire catalog has loaded.
	d, err := loadDatabase(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	return d, nil
}

func loadDatabase(f *os.File) (*Database, error) {
	if err := storage.ValidateHeader(f); err != nil {
		return nil, fmt.Errorf("validate header: %w", err)
	}

	tables, err := catalog.ListTables(f)
	if err != nil {
		return nil, fmt.Errorf("list tables: %w", err)
	}

	db := &Database{
		File:       f,
		TableNames: make(map[string]struct{}, len(tables)),
	}

	for _, r := range tables {
		if _, exists := db.TableNames[r.Name]; exists {
			return nil, fmt.Errorf("duplicate table: %s", r.Name)
		}

		db.TableNames[r.Name] = struct{}{}
	}

	return db, nil
}

func (d *Database) Close() error {
	return d.File.Close()
}
