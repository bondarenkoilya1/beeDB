package storage

import (
	shared "beeDB"
	"encoding/binary"
	"errors"
	"fmt"
)

/*
PageHeader

[0:4]   Page type
[4:8]   Next page
[8:10]  Slot count
[10:12] Free start
[12:14] Free end
[14:16] Reserved
*/

type PageHeader struct {
	Type      PageType
	NextPage  shared.PageID
	SlotCount uint16
	FreeStart uint16
	FreeEnd   uint16
}

var ErrInvalidPageHeader = errors.New("invalid page header")

// Validate checks the page layout. Following NextPage requires the pager.
func (h PageHeader) Validate() error {
	if h.Type != PageData && h.Type != PageCatalog {
		return fmt.Errorf("%w: unknown page type %d", ErrInvalidPageHeader, h.Type)
	}

	// Widen before multiplying: a corrupt slot count can overflow uint16.
	start := PageHeaderSize + int(h.SlotCount)*SlotSize
	if int(h.FreeStart) != start {
		return fmt.Errorf("%w: free start %d, want %d for %d slots", ErrInvalidPageHeader, h.FreeStart, start, h.SlotCount)
	}
	if h.FreeStart > h.FreeEnd || h.FreeEnd > PageSize {
		return fmt.Errorf("%w: free range [%d, %d) outside page or inverted", ErrInvalidPageHeader, h.FreeStart, h.FreeEnd)
	}
	return nil
}

func encodePageHeader(buffer []byte, header PageHeader) {
	binary.LittleEndian.PutUint32(buffer[0:4], header.Type)
	binary.LittleEndian.PutUint32(buffer[4:8], uint32(header.NextPage))
	binary.LittleEndian.PutUint16(buffer[8:10], header.SlotCount)
	binary.LittleEndian.PutUint16(buffer[10:12], header.FreeStart)
	binary.LittleEndian.PutUint16(buffer[12:14], header.FreeEnd)
	clear(buffer[14:16])
}

func decodePageHeader(buffer []byte) (PageHeader, error) {
	if len(buffer) != PageHeaderSize {
		return PageHeader{}, fmt.Errorf("%w: got %d bytes, want %d", ErrInvalidPageHeader, len(buffer), PageHeaderSize)
	}

	return PageHeader{
		Type:      binary.LittleEndian.Uint32(buffer[0:4]),
		NextPage:  shared.PageID(binary.LittleEndian.Uint32(buffer[4:8])),
		SlotCount: binary.LittleEndian.Uint16(buffer[8:10]),
		FreeStart: binary.LittleEndian.Uint16(buffer[10:12]),
		FreeEnd:   binary.LittleEndian.Uint16(buffer[12:14]),
	}, nil
}
