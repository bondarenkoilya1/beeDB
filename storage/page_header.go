package storage

import (
	shared "beeDB"
	"encoding/binary"
	"fmt"
	"os"
)

/*
	PageHeader

[0:4] - Page type
[4:8] - Next Page or -1
*/
type PageHeader struct {
	Type     PageType
	NextPage shared.PageID
}

func ReadPageHeader(f *os.File, id shared.PageID, b []byte) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	if len(b) != PageHeaderSize {
		return fmt.Errorf("wrong buffer size")
	}

	if _, err := f.ReadAt(b, PageOffset(id)); err != nil {
		return fmt.Errorf("read page header %d: %w", id, err)
	}

	return nil
}

func SetNextPage(f *os.File, page shared.PageID, newNext shared.PageID) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	if page == newNext {
		return fmt.Errorf("page cannot reference itself")
	}

	currentPageType, err := getPageType(f, page)
	if err != nil {
		return fmt.Errorf("get current page type: %w", err)
	}

	if newNext != InvalidPageNumber {
		nextPageType, err := getPageType(f, newNext)
		if err != nil {
			return fmt.Errorf("get next page type: %w", err)
		}

		if currentPageType != nextPageType {
			return fmt.Errorf("pages with different types cannot be linked")
		}
	}

	var buffer [4]byte
	binary.LittleEndian.PutUint32(buffer[:], uint32(newNext))

	if _, err := f.WriteAt(buffer[:], PageOffset(page)+4); err != nil {
		return fmt.Errorf("write new next page number: %w", err)
	}

	return nil
}

func FindLastPageInChain(f *os.File, page shared.PageID) (shared.PageID, error) {
	var buffer [PageHeaderSize]byte

	for {
		if err := ReadPageHeader(f, page, buffer[:]); err != nil {
			return 0, fmt.Errorf("find last page in chain: %w", err)
		}

		next := shared.PageID(binary.LittleEndian.Uint32(buffer[4:8]))
		if next == InvalidPageNumber {
			return page, nil
		}

		page = next
	}
}

// ChainPages returns IDs of all pages in the chain starting at start, in order.
// It fails if a page has a type other than want, or if the chain contains a cycle.
func ChainPages(f *os.File, start shared.PageID, want PageType) ([]shared.PageID, error) {
	if f == nil {
		return nil, shared.ErrInvalidFile
	}

	var buffer [PageHeaderSize]byte
	visited := make(map[shared.PageID]struct{})
	var pages []shared.PageID

	page := start
	for {
		if _, seen := visited[page]; seen {
			return nil, fmt.Errorf("cycle in page chain at page %d", page)
		}
		visited[page] = struct{}{}

		if err := ReadPageHeader(f, page, buffer[:]); err != nil {
			return nil, fmt.Errorf("chain pages: %w", err)
		}

		header, err := decodePageHeader(buffer[:])
		if err != nil {
			return nil, fmt.Errorf("chain pages: decode header of page %d: %w", page, err)
		}

		if header.Type != want {
			return nil, fmt.Errorf("page %d has type %d, want %d", page, header.Type, want)
		}

		pages = append(pages, page)

		if header.NextPage == InvalidPageNumber {
			return pages, nil
		}
		page = header.NextPage
	}
}

func encodePageHeader(header PageHeader) []byte {
	buffer := make([]byte, PageHeaderSize)
	binary.LittleEndian.PutUint32(buffer[0:4], header.Type)
	binary.LittleEndian.PutUint32(buffer[4:8], uint32(header.NextPage))

	return buffer
}

func decodePageHeader(header []byte) (PageHeader, error) {
	if len(header) != PageHeaderSize {
		return PageHeader{}, fmt.Errorf("invalid page header size")
	}

	return PageHeader{
		Type:     PageType(binary.LittleEndian.Uint32(header[0:4])),
		NextPage: shared.PageID(binary.LittleEndian.Uint32(header[4:8])),
	}, nil
}

func getPageType(f *os.File, page shared.PageID) (PageType, error) {
	if f == nil {
		return 0, shared.ErrInvalidFile
	}

	buffer := make([]byte, PageHeaderSize)
	if err := ReadPageHeader(f, page, buffer); err != nil {
		return 0, fmt.Errorf("get page type: %w", err)
	}

	header, err := decodePageHeader(buffer)
	if err != nil {
		return 0, fmt.Errorf("get page type: %w", err)
	}

	return header.Type, nil
}
