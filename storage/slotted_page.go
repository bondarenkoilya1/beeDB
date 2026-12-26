package storage

import (
	"encoding/binary"
	"errors"
	"fmt"
)

var (
	ErrCorruptSlot   = errors.New("corrupted slot")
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

func validateSlottedPageHeader(data []byte) error {
	if len(data) != PageSize {
		return fmt.Errorf("invalid page size: got %d, want %d", len(data), PageSize)
	}
	header, err := decodePageHeader(data[:PageHeaderSize])
	if err != nil {
		return err
	}
	return header.Validate()
}

func LoadSlottedPage(data []byte) (*SlottedPage, error) {
	if err := validateSlottedPageHeader(data); err != nil {
		return nil, err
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
	encodePageHeader(p.data[:PageHeaderSize], header)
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

	if len(record) <= p.FreeSpace()-SlotSize {
		return p.insertRecord(record), nil
	}

	// Keep the original page intact if compaction cannot make enough room.
	if len(record) > PageSize-int(p.Header().FreeStart)-SlotSize {
		return 0, ErrPageFull
	}
	var buf [PageSize]byte
	packed := SlottedPage{data: buf[:]}
	if err := p.packInto(&packed, 0, nil); err != nil {
		return 0, err
	}
	if len(record) > packed.FreeSpace()-SlotSize {
		return 0, ErrPageFull
	}
	id := packed.insertRecord(record)
	copy(p.data, packed.data)
	return id, nil
}

// insertRecord requires enough contiguous space for the record and its slot.
func (p *SlottedPage) insertRecord(record []byte) SlotID {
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

	return id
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
		return nil, fmt.Errorf("%w %d", ErrCorruptSlot, id)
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

// Update replaces a live record without changing its SlotID.
// On error the original page is unchanged.
func (p *SlottedPage) Update(id SlotID, record []byte) error {
	if len(record) == 0 {
		return ErrEmptyRecord
	}
	if err := validateSlottedPageHeader(p.data); err != nil {
		return err
	}
	slot, err := p.readSlot(id)
	if err != nil {
		return err
	}
	if slot.Length == 0 {
		return ErrRecordDeleted
	}
	if len(record) <= int(slot.Length) {
		return p.replaceInPlace(id, slot, record)
	}

	var buf [PageSize]byte
	packed := SlottedPage{data: buf[:]}
	if err := p.packInto(&packed, id, record); err != nil {
		return err
	}
	copy(p.data, packed.data)
	return nil
}

func (p *SlottedPage) replaceInPlace(id SlotID, slot Slot, record []byte) error {
	h := p.Header()
	start := int(slot.Offset)
	end := start + int(slot.Length)
	if start < int(h.FreeEnd) || end > PageSize {
		return fmt.Errorf("%w %d", ErrCorruptSlot, id)
	}
	// A corrupt neighbor must not share bytes with the record being overwritten.
	for other := SlotID(0); other < SlotID(h.SlotCount); other++ {
		if other == id {
			continue
		}
		s, err := p.readSlot(other)
		if err != nil {
			return err
		}
		if s.Length != 0 && int(s.Offset) < end && int(s.Offset)+int(s.Length) > start {
			return fmt.Errorf("%w %d: overlaps slot %d", ErrCorruptSlot, id, other)
		}
	}

	// Keep the right edge fixed so a shrinking boundary record frees space immediately.
	offset := end - len(record)
	copy(p.data[offset:end], record)
	clear(p.data[start:offset])
	if offset != start {
		p.writeSlot(id, Slot{Offset: uint16(offset), Length: uint16(len(record))})
		if slot.Offset == h.FreeEnd {
			h.FreeEnd = uint16(offset)
			p.writeHeader(h)
		}
	}
	return nil
}

// Compact packs live records against the end of the page, preserving all slot IDs.
func (p *SlottedPage) Compact() error {
	var buf [PageSize]byte
	packed := SlottedPage{data: buf[:]}
	if err := p.packInto(&packed, 0, nil); err != nil {
		return err
	}
	copy(p.data, packed.data)
	return nil
}

// liveBytes checks the original layout before moving any records. Each bit
// represents one byte of the page. Mark up to 64 bytes at a time.
func (p *SlottedPage) liveBytes(h PageHeader) (int, error) {
	var used [(PageSize + 63) / 64]uint64
	total := 0
	for id := SlotID(0); id < SlotID(h.SlotCount); id++ {
		slot, err := p.readSlot(id)
		if err != nil {
			return 0, err
		}
		if slot.Length == 0 {
			continue
		}
		start := int(slot.Offset)
		limit := start + int(slot.Length)
		if start < int(h.FreeEnd) || limit > PageSize {
			return 0, fmt.Errorf("%w %d: range [%d, %d) outside record area", ErrCorruptSlot, id, start, limit)
		}
		for pos := start; pos < limit; {
			word := pos / 64
			wordEnd := (word + 1) * 64
			next := min(limit, wordEnd)
			// Exclude bytes before pos and at or after next in this word.
			mask := ^uint64(0) << (pos % 64)
			mask &= ^uint64(0) >> (wordEnd - next)
			if used[word]&mask != 0 {
				return 0, fmt.Errorf("%w %d: overlapping record", ErrCorruptSlot, id)
			}
			used[word] |= mask
			pos = next
		}
		total += int(slot.Length)
	}
	return total, nil
}

// packInto builds a separate page so moving one record cannot overwrite another.
// A non-nil replacement takes the place of the old record during packing.
// dst must be a fresh, zeroed page buffer.
func (p *SlottedPage) packInto(dst *SlottedPage, replaceID SlotID, replacement []byte) error {
	if err := validateSlottedPageHeader(p.data); err != nil {
		return err
	}
	h := p.Header()
	live, err := p.liveBytes(h)
	if err != nil {
		return err
	}
	if replacement != nil {
		old, err := p.readSlot(replaceID)
		if err != nil {
			return err
		}
		if len(replacement) > PageSize-int(h.FreeStart)-live+int(old.Length) {
			return ErrPageFull
		}
	}

	end := PageSize
	for id := SlotID(0); id < SlotID(h.SlotCount); id++ {
		slot, err := p.readSlot(id)
		if err != nil {
			return err
		}
		if slot.Length == 0 {
			continue
		}
		start := int(slot.Offset)
		record := p.data[start : start+int(slot.Length)]
		if replacement != nil && id == replaceID {
			record = replacement
		}
		end -= len(record)
		copy(dst.data[end:], record)
		dst.writeSlot(id, Slot{Offset: uint16(end), Length: uint16(len(record))})
	}
	h.FreeEnd = uint16(end)
	dst.writeHeader(h)
	return nil
}
