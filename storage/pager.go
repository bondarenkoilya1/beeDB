package storage

import (
	shared "beeDB"
	"fmt"
	"os"
)

func PageOffset(id shared.PageID) int64 {
	return HeaderSize + PageSize*int64(id)
}

func PagesRequired(size int) int {
	if size == 0 {
		return 0
	}

	return (size + PageSize - 1) / PageSize
}

func ReadPage(f *os.File, id shared.PageID, b []byte) error {
	if len(b) != PageSize {
		return fmt.Errorf("invalid page buffer size: %d", len(b))
	}

	_, err := f.ReadAt(b, PageOffset(id))
	return err
}

// WritePage accepts data maximum of PageSize-PageHeaderSize bytes
func WritePage(f *os.File, id shared.PageID, header PageHeader, data []byte) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	if len(data) != PageSize-PageHeaderSize {
		return fmt.Errorf("write page %d: invalid payload size %d", id, PageSize)
	}

	buffer := make([]byte, PageSize)

	copy(buffer, encodePageHeader(header))
	copy(buffer[PageHeaderSize:], data)

	if _, err := f.WriteAt(buffer, PageOffset(id)); err != nil {
		return fmt.Errorf("write page %d: %w", id, err)
	}

	return nil
}

func AllocPage(f *os.File) (shared.PageID, error) {
	if f == nil {
		return 0, shared.ErrInvalidFile
	}

	count, err := GetPageCount(f)
	if err != nil {
		return 0, fmt.Errorf("get page count: %w", err)
	}

	if err := UpdatePageCount(f, count+1); err != nil {
		return 0, fmt.Errorf("update page count: %w", err)
	}

	return shared.PageID(count), nil
}
