package cli

import (
	"beeDB/catalog"
	"beeDB/internal/db"
	"beeDB/relation"
	"beeDB/storage"
	"fmt"
)

func HandleCreateRelation(db *db.Database, command string) error {
	r, err := relation.ParseCreateRelation(command)
	if err != nil {
		return fmt.Errorf("parse create relation command: %w", err)
	}

	if _, exists := db.RelationNames[r.Name]; exists {
		return fmt.Errorf("relation %s already exists", r.Name)
	}

	encoded, err := relation.EncodeSchema(r)
	if err != nil {
		return fmt.Errorf("create relation template: %w", err)
	}

	// 1) Allocate a data page.
	_, err = storage.AllocPage(db.File, storage.PageData)
	if err != nil {
		return fmt.Errorf("alloc data page: %w", err)
	}

	// 2) Add the relation schema to the catalog.
	if err := catalog.AddRelation(db.File, encoded); err != nil {
		return fmt.Errorf("add relation to catalog: %w", err)
	}

	db.RelationNames[r.Name] = struct{}{}
	return nil
}
