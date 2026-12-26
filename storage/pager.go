package storage

import (
	shared "beeDB"
	"errors"
	"fmt"
	"os"
)

var ErrInvalidPageID = errors.New("invalid page ID")

func PageOffset(id shared.PageID) int64 {
	return HeaderSize + PageSize*int64(id)
}

func checkPageIO(f *os.File, id shared.PageID, b []byte) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	if len(b) != PageSize {
		return fmt.Errorf(
			"invalid page buffer size: %d",
			len(b),
		)
	}

	if id == InvalidPageNumber {
		return ErrInvalidPageID
	}
	return nil
}

// ReadPage reads exactly one page. Discard the buffer on error.
func ReadPage(f *os.File, id shared.PageID, b []byte) error {
	if err := checkPageIO(f, id, b); err != nil {
		return err
	}
	_, err := f.ReadAt(b, PageOffset(id))
	return err
}

func WritePage(f *os.File, id shared.PageID, b []byte) error {
	if err := checkPageIO(f, id, b); err != nil {
		return err
	}
	_, err := f.WriteAt(b, PageOffset(id))
	return err
}

func ReadSlottedPage(
	f *os.File,
	id shared.PageID,
) (*SlottedPage, error) {
	buffer := make([]byte, PageSize)

	if err := ReadPage(f, id, buffer); err != nil {
		return nil, err
	}

	return LoadSlottedPage(buffer)
}

func WriteSlottedPage(
	f *os.File,
	id shared.PageID,
	page *SlottedPage,
) error {
	if page == nil {
		return fmt.Errorf("nil page")
	}

	if err := validateSlottedPageHeader(page.Bytes()); err != nil {
		return fmt.Errorf("write page %d: %w", id, err)
	}
	return WritePage(f, id, page.Bytes())
}

func AllocPage(f *os.File, pageType PageType) (shared.PageID, error) {
	if f == nil {
		return 0, shared.ErrInvalidFile
	}

	count, err := GetPageCount(f)
	if err != nil {
		return 0, fmt.Errorf("get page count: %w", err)
	}

	if count == 0 {
		return 0, fmt.Errorf("%w: cannot allocate over the catalog root", shared.ErrInvalidFile)
	}
	if shared.PageID(count) == InvalidPageNumber {
		return 0, fmt.Errorf("page limit reached")
	}

	id := shared.PageID(count)
	page := NewSlottedPage(pageType)

	if err := WriteSlottedPage(f, id, page); err != nil {
		return 0, fmt.Errorf("initialize page %d: %w", id, err)
	}

	if err := UpdatePageCount(f, count+1); err != nil {
		return 0, fmt.Errorf("update page count: %w", err)
	}

	return id, nil
}
