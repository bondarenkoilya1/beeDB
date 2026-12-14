package cli

import (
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

	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open file %q: %w", path, err)
	}
	defer file.Close()

	pageCount, err := storage.GetPageCount(file)
	if err != nil {
		return fmt.Errorf("create relation: %w", err)
	}

	// calculate required pages, allocates
	required := storage.PagesRequired(len(encoded))
	data := make([]byte, required*storage.PageSize)
	copy(data, encoded)

	// calculate offset and write pages
	offset := int64(storage.HeaderSize) +
		int64(pageCount)*int64(storage.PageSize)
	if _, err := file.WriteAt(data, offset); err != nil {
		return fmt.Errorf("write relation: %w", err)
	}

	if err := storage.UpdatePageCount(file, pageCount+uint32(required)); err != nil {
		return fmt.Errorf("create relation: %w", err)
	}

	// update catalog
	fmt.Println(string(encoded))

	return nil
}
