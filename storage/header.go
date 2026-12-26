package storage

import (
	shared "beeDB"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

/*
  [0:8]    Magic bytes
  [8:12]   Page size
  [12:16]  Page count
  [16:20]  System catalog root page
  [20:24]  Format version (zero in legacy files)
  [24:512] Reserved
*/

const (
	fileMagic                     = "beeDB\x00\x00\x00"
	formatVersion                 = 1
	CatalogRootPage shared.PageID = 0
)

type Header struct {
	Magic       string
	PageSize    uint32
	PageCount   uint32
	CatalogRoot shared.PageID
	Version     uint32
}

// ReadHeader decodes the on-disk fields without trusting their values.
func ReadHeader(f *os.File) (Header, error) {
	if f == nil {
		return Header{}, shared.ErrInvalidFile
	}

	var b [HeaderSize]byte
	n, err := f.ReadAt(b[:], 0)
	if err == io.EOF {
		return Header{}, fmt.Errorf("%w: short header: got %d bytes, want %d", shared.ErrInvalidFile, n, HeaderSize)
	}
	if err != nil {
		return Header{}, fmt.Errorf("read header: %w", err)
	}

	return Header{
		Magic:       string(b[:8]),
		PageSize:    binary.LittleEndian.Uint32(b[8:12]),
		PageCount:   binary.LittleEndian.Uint32(b[12:16]),
		CatalogRoot: shared.PageID(binary.LittleEndian.Uint32(b[16:20])),
		Version:     binary.LittleEndian.Uint32(b[20:24]),
	}, nil
}

// ValidateHeader checks the file layout before the catalog reads any pages.
func ValidateHeader(f *os.File) error {
	h, err := ReadHeader(f)
	if err != nil {
		return err
	}
	if h.Magic != fileMagic {
		return fmt.Errorf("%w: invalid beeDB signature", shared.ErrInvalidFile)
	}
	if h.Version != 0 && h.Version != formatVersion {
		return fmt.Errorf("%w: unsupported format version %d", shared.ErrInvalidFile, h.Version)
	}
	if h.PageSize != PageSize {
		return fmt.Errorf("%w: page size %d, want %d", shared.ErrInvalidFile, h.PageSize, PageSize)
	}
	if h.PageCount == 0 {
		return fmt.Errorf("%w: zero page count, missing catalog", shared.ErrInvalidFile)
	}
	if h.CatalogRoot != CatalogRootPage {
		return fmt.Errorf("%w: catalog root %d, want %d", shared.ErrInvalidFile, h.CatalogRoot, CatalogRootPage)
	}

	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("stat database: %w", err)
	}
	want := HeaderSize + int64(h.PageCount)*PageSize
	if info.Size() != want {
		return fmt.Errorf("%w: file size %d, want %d for %d pages", shared.ErrInvalidFile, info.Size(), want, h.PageCount)
	}
	return nil
}

func WriteHeader(f *os.File) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	buffer := make([]byte, HeaderSize)
	copy(buffer[0:8], fileMagic)
	binary.LittleEndian.PutUint32(buffer[8:12], PageSize)
	binary.LittleEndian.PutUint32(buffer[12:16], 1)
	binary.LittleEndian.PutUint32(buffer[16:20], uint32(CatalogRootPage))
	binary.LittleEndian.PutUint32(buffer[20:24], formatVersion)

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
