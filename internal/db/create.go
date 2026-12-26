package db

import (
	"beeDB/catalog"
	"beeDB/storage"
	"fmt"
	"os"
)

func CreateDB(filepath string) error {
	f, err := os.OpenFile(
		filepath,
		os.O_RDWR|os.O_CREATE|os.O_EXCL,
		0644,
	)
	if err != nil {
		return err
	}
	success := false

	defer func() {
		f.Close()

		if !success {
			os.Remove(filepath)
		}
	}()

	if err = storage.WriteHeader(f); err != nil {
		return err
	}

	if err := catalog.AddCatalogPage(f, storage.CatalogRootPage, nil); err != nil {
		return fmt.Errorf("initialize catalog: %w", err)
	}

	success = true
	return nil
}
