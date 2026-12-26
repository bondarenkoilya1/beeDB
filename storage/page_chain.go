package storage

import (
	shared "beeDB"
	"errors"
	"fmt"
	"os"
)

var ErrPageCycle = errors.New("cycle in page chain")

// walkChain validates each complete page with one reusable buffer.
// A nil want means the first page determines the type of the chain.
func walkChain(f *os.File, start shared.PageID, want *PageType, visit func(shared.PageID) error) error {
	count, err := GetPageCount(f)
	if err != nil {
		return err
	}

	seen := make(map[shared.PageID]struct{})
	var buf [PageSize]byte
	var typ PageType
	if want != nil {
		typ = *want
	}
	for id := start; id != InvalidPageNumber; {
		if uint32(id) >= count {
			return fmt.Errorf("%w: page %d outside count %d", ErrInvalidPageID, id, count)
		}
		if _, ok := seen[id]; ok {
			return fmt.Errorf("%w at page %d", ErrPageCycle, id)
		}
		seen[id] = struct{}{}
		if err := ReadPage(f, id, buf[:]); err != nil {
			return fmt.Errorf("read page %d: %w", id, err)
		}
		h, err := decodePageHeader(buf[:PageHeaderSize])
		if err != nil {
			return fmt.Errorf("page %d: %w", id, err)
		}
		if err := h.Validate(); err != nil {
			return fmt.Errorf("page %d: %w", id, err)
		}
		if want == nil && id == start {
			typ = h.Type
		}
		if h.Type != typ {
			return fmt.Errorf("page %d: got type %d, want %d", id, h.Type, typ)
		}
		if err := visit(id); err != nil {
			return err
		}
		id = h.NextPage
	}
	return nil
}

func FindLastPageInChain(f *os.File, start shared.PageID) (shared.PageID, error) {
	if start == InvalidPageNumber {
		return 0, ErrInvalidPageID
	}
	var last shared.PageID
	err := walkChain(f, start, nil, func(id shared.PageID) error {
		last = id
		return nil
	})
	if err != nil {
		return 0, err
	}
	return last, nil
}

func ChainPages(f *os.File, start shared.PageID, want PageType) ([]shared.PageID, error) {
	if f == nil {
		return nil, shared.ErrInvalidFile
	}
	if start == InvalidPageNumber {
		return nil, nil
	}
	var pages []shared.PageID
	err := walkChain(f, start, &want, func(id shared.PageID) error {
		pages = append(pages, id)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return pages, nil
}

func SetNextPage(f *os.File, page, newNext shared.PageID) error {
	count, err := GetPageCount(f)
	if err != nil {
		return err
	}
	if uint32(page) >= count {
		return fmt.Errorf("%w: page %d outside count %d", ErrInvalidPageID, page, count)
	}
	if page == newNext {
		return fmt.Errorf("%w at page %d", ErrPageCycle, page)
	}
	sp, err := ReadSlottedPage(f, page)
	if err != nil {
		return fmt.Errorf("read page %d: %w", page, err)
	}
	h := sp.Header()
	if newNext != InvalidPageNumber {
		// A link back to the source anywhere in the suffix would close a cycle.
		err := walkChain(f, newNext, &h.Type, func(id shared.PageID) error {
			if id == page {
				return fmt.Errorf("%w at page %d", ErrPageCycle, id)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	h.NextPage = newNext
	sp.writeHeader(h)
	return WriteSlottedPage(f, page, sp)
}
