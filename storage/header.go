package storage

import (
	shared "beeDB"
	"encoding/binary"
	"fmt"
	"os"
)

/*
  [0:8]    Magic bytes
  [8:12]   Page size
  [12:16]  Page count
  [16:20]  System catalog root page
  [20:512] Reserved
*/

func WriteHeader(f *os.File) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	buffer := make([]byte, HeaderSize)
	copy(buffer[0:8], shared.AppName)
	binary.LittleEndian.PutUint32(buffer[8:12], PageSize)
	binary.LittleEndian.PutUint32(buffer[12:16], 1)
	binary.LittleEndian.PutUint32(buffer[16:20], 0)

	_, err := f.WriteAt(buffer, 0)
	if err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	return nil
}

func GetPageCount(f *os.File) (uint32, error) {
	if f == nil {
		return 0, shared.ErrInvalidFile
	}

	buffer := make([]byte, 4)
	if _, err := f.ReadAt(buffer, 12); err != nil {
		return 0, fmt.Errorf("read page count: %w", err)
	}

	return binary.LittleEndian.Uint32(buffer), nil
}

func UpdatePageCount(f *os.File, new uint32) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	buffer := make([]byte, 4)
	binary.LittleEndian.PutUint32(buffer, new)
	if _, err := f.WriteAt(buffer, 12); err != nil {
		return fmt.Errorf("update page count: %w", err)
	}

	return nil
}
