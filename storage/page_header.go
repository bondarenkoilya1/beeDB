package storage

import (
	shared "beeDB"
	"encoding/binary"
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

func encodePageHeader(header PageHeader) []byte {
	buffer := make([]byte, PageHeaderSize)

	binary.LittleEndian.PutUint32(buffer[0:4], header.Type)
	binary.LittleEndian.PutUint32(buffer[4:8], uint32(header.NextPage))
	binary.LittleEndian.PutUint16(buffer[8:10], header.SlotCount)
	binary.LittleEndian.PutUint16(buffer[10:12], header.FreeStart)
	binary.LittleEndian.PutUint16(buffer[12:14], header.FreeEnd)

	return buffer
}

func decodePageHeader(buffer []byte) (PageHeader, error) {
	if len(buffer) != PageHeaderSize {
		return PageHeader{}, fmt.Errorf("invalid page header size")
	}

	return PageHeader{
		Type:      binary.LittleEndian.Uint32(buffer[0:4]),
		NextPage:  shared.PageID(binary.LittleEndian.Uint32(buffer[4:8])),
		SlotCount: binary.LittleEndian.Uint16(buffer[8:10]),
		FreeStart: binary.LittleEndian.Uint16(buffer[10:12]),
		FreeEnd:   binary.LittleEndian.Uint16(buffer[12:14]),
	}, nil
}
