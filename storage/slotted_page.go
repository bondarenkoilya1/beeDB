package storage

import (
	"encoding/binary"
	"errors"
	"fmt"
)

var (
	ErrPageFull      = errors.New("page is full")
	ErrInvalidSlot   = errors.New("invalid slot")
	ErrRecordDeleted = errors.New("record is deleted")
	ErrEmptyRecord   = errors.New("empty record")
)

type SlotID uint16

type Slot struct {
	Offset uint16
	Length uint16
}

type SlottedPage struct {
	data []byte
}

func LoadSlottedPage(data []byte) (*SlottedPage, error) {
	if len(data) != PageSize {
		return nil, fmt.Errorf("invalid page size")
	}

	header, err := decodePageHeader(data[:PageHeaderSize])
	if err != nil {
		return nil, err
	}

	expectedStart := PageHeaderSize +
		int(header.SlotCount)*SlotSize

	if int(header.FreeStart) != expectedStart ||
		header.FreeStart > header.FreeEnd ||
		header.FreeEnd > PageSize {
		return nil, fmt.Errorf("corrupted page header")
	}

	buffer := make([]byte, PageSize)
	copy(buffer, data)

	return &SlottedPage{
		data: buffer,
	}, nil
}

func NewSlottedPage(pageType PageType) *SlottedPage {
	p := &SlottedPage{
		data: make([]byte, PageSize),
	}

	header := PageHeader{
		Type:      pageType,
		NextPage:  InvalidPageNumber,
		SlotCount: 0,
		FreeStart: PageHeaderSize,
		FreeEnd:   PageSize,
	}

	p.writeHeader(header)

	return p
}

func (p *SlottedPage) writeHeader(header PageHeader) {
	copy(p.data[:PageHeaderSize], encodePageHeader(header))
}

func (p *SlottedPage) Header() PageHeader {
	header, _ := decodePageHeader(
		p.data[:PageHeaderSize],
	)

	return header
}

func (p *SlottedPage) Bytes() []byte {
	return p.data
}

func (p *SlottedPage) FreeSpace() int {
	header := p.Header()

	return int(header.FreeEnd) - int(header.FreeStart)
}

func slotOffset(id SlotID) int {
	return PageHeaderSize + int(id)*SlotSize
}

func (p *SlottedPage) readSlot(id SlotID) (Slot, error) {
	header := p.Header()

	if uint16(id) >= header.SlotCount {
		return Slot{}, ErrInvalidSlot
	}

	offset := slotOffset(id)

	return Slot{
		Offset: binary.LittleEndian.Uint16(p.data[offset : offset+2]),
		Length: binary.LittleEndian.Uint16(p.data[offset+2 : offset+4]),
	}, nil
}

func (p *SlottedPage) writeSlot(id SlotID, slot Slot) {
	offset := slotOffset(id)

	binary.LittleEndian.PutUint16(p.data[offset:offset+2], slot.Offset)
	binary.LittleEndian.PutUint16(p.data[offset+2:offset+4], slot.Length)
}

func (p *SlottedPage) Insert(record []byte) (SlotID, error) {
	if len(record) == 0 {
		return 0, ErrEmptyRecord
	}

	if len(record) > p.FreeSpace()-SlotSize {
		return 0, ErrPageFull
	}

	header := p.Header()

	id := SlotID(header.SlotCount)

	header.FreeEnd -= uint16(len(record))

	copy(p.data[header.FreeEnd:], record)

	p.writeSlot(id, Slot{
		Offset: header.FreeEnd,
		Length: uint16(len(record)),
	})

	header.SlotCount++
	header.FreeStart += SlotSize

	p.writeHeader(header)

	return id, nil
}

func (p *SlottedPage) Read(id SlotID) ([]byte, error) {
	slot, err := p.readSlot(id)
	if err != nil {
		return nil, err
	}

	if slot.Length == 0 {
		return nil, ErrRecordDeleted
	}

	start := int(slot.Offset)
	end := start + int(slot.Length)

	if start < int(p.Header().FreeEnd) || end > PageSize {
		return nil, fmt.Errorf("corrupted slot %d", id)
	}

	record := make([]byte, slot.Length)
	copy(record, p.data[start:end])

	return record, nil
}

func (p *SlottedPage) Delete(id SlotID) error {
	slot, err := p.readSlot(id)
	if err != nil {
		return err
	}

	if slot.Length == 0 {
		return ErrRecordDeleted
	}

	p.writeSlot(id, Slot{})

	return nil
}

// todo: write compact
