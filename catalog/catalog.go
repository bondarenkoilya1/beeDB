package catalog

import (
	shared "beeDB"
	"beeDB/relation"
	"beeDB/storage"
	"errors"
	"fmt"
	"os"
	"regexp"
)

const rootPage = storage.CatalogRootPage

var signatureRe = regexp.MustCompile(`\[relation:.+?;cells:.+?]`)

func AddCatalogPage(f *os.File, page shared.PageID, b []byte) error {
	var last shared.PageID

	if page != rootPage {
		var err error

		last, err = storage.FindLastPageInChain(f, rootPage)
		if err != nil {
			return fmt.Errorf("find catalog tail: %w", err)
		}
	}

	sp := storage.NewSlottedPage(storage.PageCatalog)

	if len(b) > 0 {
		if _, err := sp.Insert(b); err != nil {
			return fmt.Errorf("insert catalog record: %w", err)
		}
	}

	if err := storage.WriteSlottedPage(f, page, sp); err != nil {
		return fmt.Errorf("write catalog page %d: %w", page, err)
	}

	if page != rootPage {
		if err := storage.SetNextPage(f, last, page); err != nil {
			return fmt.Errorf(
				"link catalog page %d to %d: %w",
				last, page, err,
			)
		}
	}

	return nil
}

// ListRelations reads the whole system catalog chain.
func ListRelations(f *os.File) ([]relation.Relation, error) {
	if f == nil {
		return nil, shared.ErrInvalidFile
	}

	pages, err := storage.ChainPages(f, rootPage, storage.PageCatalog)
	if err != nil {
		return nil, fmt.Errorf("walk catalog chain: %w", err)
	}

	payload, err := readPayload(f, pages)
	if err != nil {
		return nil, fmt.Errorf("read catalog payload: %w", err)
	}

	signatures := signatureRe.FindAll(payload, -1)

	relations := make([]relation.Relation, 0, len(signatures))

	for _, s := range signatures {
		r, err := relation.DecodeSchema(s)
		if err != nil {
			return nil, fmt.Errorf("decode relation %q: %w", s, err)
		}

		relations = append(relations, r)
	}

	return relations, nil
}

// readPayload concatenates records in page and slot order.
func readPayload(f *os.File, pages []shared.PageID) ([]byte, error) {
	var payload []byte

	for _, id := range pages {
		page, err := storage.ReadSlottedPage(f, id)
		if err != nil {
			return nil, fmt.Errorf("read page %d: %w", id, err)
		}

		header := page.Header()

		for i := uint16(0); i < header.SlotCount; i++ {
			record, err := page.Read(storage.SlotID(i))

			if errors.Is(err, storage.ErrRecordDeleted) {
				continue
			}

			if err != nil {
				return nil, fmt.Errorf(
					"read page %d slot %d: %w",
					id, i, err,
				)
			}

			payload = append(payload, record...)
		}
	}

	return payload, nil
}

func AddRelation(f *os.File, s []byte) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	if len(s) == 0 {
		return fmt.Errorf("add relation: empty record")
	}

	if len(s) > storage.PageSize-storage.PageHeaderSize-storage.SlotSize {
		return storage.ErrPageFull
	}

	last, err := storage.FindLastPageInChain(f, rootPage)
	if err != nil {
		return fmt.Errorf("find catalog tail: %w", err)
	}

	page, err := storage.ReadSlottedPage(f, last)
	if err != nil {
		return fmt.Errorf("read catalog tail %d: %w", last, err)
	}

	_, err = page.Insert(s)

	if err == nil {
		return storage.WriteSlottedPage(f, last, page)
	}

	if !errors.Is(err, storage.ErrPageFull) {
		return fmt.Errorf("insert relation: %w", err)
	}

	id, err := storage.AllocPage(f, storage.PageCatalog)
	if err != nil {
		return fmt.Errorf("alloc catalog page: %w", err)
	}

	if err := AddCatalogPage(f, id, s); err != nil {
		return fmt.Errorf("add catalog page %d: %w", id, err)
	}

	return nil
}
