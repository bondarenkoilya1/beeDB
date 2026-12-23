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

	// 1) страница под данные самой таблицы
	dataPage, err := storage.AllocPage(db.File)
	if err != nil {
		return fmt.Errorf("alloc data page: %w", err)
	}

	header := storage.PageHeader{
		Type:     storage.PageData,
		NextPage: storage.InvalidPageNumber,
	}
	empty := make([]byte, storage.PayloadSize)
	if err := storage.WritePage(db.File, dataPage, header, empty); err != nil {
		return fmt.Errorf("write data page %d: %w", dataPage, err)
	}

	// 2) описание таблицы в каталог
	if err := catalog.AddRelation(db.File, encoded); err != nil {
		return fmt.Errorf("add relation to catalog: %w", err)
	}

	return nil
}
