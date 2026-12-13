package catalog

import (
	shared "beeDB"
	"beeDB/relation"
	"beeDB/storage"
	"fmt"
	"os"
	"regexp"
)

const rootPage shared.PageID = 0

var signatureRe = regexp.MustCompile(`\[relation:.+?;cells:.+?]`)

// AddCatalogPage automatically installs the nextPage to InvalidPageNumber
// because we suggest that you almost always may not know its value
func AddCatalogPage(f *os.File, page shared.PageID, b []byte) error {
	const root shared.PageID = 0
	const payloadSize = storage.PageSize - storage.PageHeaderSize
	if b == nil {
		b = make([]byte, payloadSize)
	} else if len(b) != payloadSize {
		return fmt.Errorf("invalid catalog page buffer size: got %d, want %d", len(b), payloadSize)
	}

	var last shared.PageID
	if page != root {
		var err error
		last, err = storage.FindLastPageInChain(f, root)
		if err != nil {
			return fmt.Errorf("find catalog tail: %w", err)
		}
	}

	header := storage.PageHeader{
		Type:     storage.PageCatalog,
		NextPage: storage.InvalidPageNumber,
	}
	if err := storage.WritePage(f, page, header, b); err != nil {
		return fmt.Errorf("write catalog page %d: %w", page, err)
	}

	if page != root {
		if err := storage.SetNextPage(f, last, page); err != nil {
			return fmt.Errorf("link catalog page %d to %d: %w", last, page, err)
		}
	}

	return nil
}

// ListRelations reads the whole system catalog chain starting at the root page
// and returns every relation stored in it.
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
		r, err := decode(string(s))
		if err != nil {
			return nil, fmt.Errorf("decode relation %q: %w", s, err)
		}
		relations = append(relations, r)
	}

	return relations, nil
}

// readPayload concatenates page payloads (without headers) in chain order.
func readPayload(f *os.File, pages []shared.PageID) ([]byte, error) {
	const payloadSize = storage.PageSize - storage.PageHeaderSize

	page := make([]byte, storage.PageSize) // reused for every page
	payload := make([]byte, 0, len(pages)*payloadSize)

	for _, p := range pages {
		if err := storage.ReadPage(f, p, page); err != nil {
			return nil, fmt.Errorf("read page %d: %w", p, err)
		}
		payload = append(payload, page[storage.PageHeaderSize:]...)
	}

	return payload, nil
}
