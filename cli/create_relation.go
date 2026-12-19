package cli

import (
	"beeDB/catalog"
	"beeDB/relation"
	"beeDB/storage"
	"fmt"
	"os"
)

func HandleCreateRelation(path string, r relation.Relation) error {
	encoded, err := relation.Encode(r)
	if err != nil {
		return fmt.Errorf("create relation template: %w", err)
	}

	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open file %q: %w", path, err)
	}
	defer f.Close()

	// 1) страница под данные самой таблицы
	dataPage, err := storage.AllocPage(f)
	if err != nil {
		return fmt.Errorf("alloc data page: %w", err)
	}

	header := storage.PageHeader{
		Type:     storage.PageData,
		NextPage: storage.InvalidPageNumber,
	}
	empty := make([]byte, storage.PayloadSize)
	if err := storage.WritePage(f, dataPage, header, empty); err != nil {
		return fmt.Errorf("write data page %d: %w", dataPage, err)
	}

	// 2) описание таблицы в каталог
	if err := catalog.AddRelation(f, encoded); err != nil {
		return fmt.Errorf("add relation to catalog: %w", err)
	}

	_, err = relation.ParseCreateRelation("CREATE RELATION ava (age INTEGER, sex INTEGER, cars integer, cars integer);")
	if err != nil {
		return err
	}

	return nil
}
