package db

import (
	"beeDB/catalog"
	"beeDB/storage"
	"errors"
	"fmt"
	"os"
)

func CreateDB(filepath string) (err error) {
	f, err := os.OpenFile(
		filepath,
		os.O_RDWR|os.O_CREATE|os.O_EXCL,
		0644,
	)
	if err != nil {
		return err
	}
	// Only a file created by this call is eligible for cleanup.
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close new database: %w", closeErr))
		}
		if err != nil {
			if removeErr := os.Remove(filepath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				err = errors.Join(err, fmt.Errorf("remove incomplete database: %w", removeErr))
			}
		}
	}()

	if err = storage.WriteHeader(f); err != nil {
		return err
	}

	if err := catalog.AddCatalogPage(f, storage.CatalogRootPage, nil); err != nil {
		return fmt.Errorf("initialize catalog: %w", err)
	}

	return nil
}
