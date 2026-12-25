package storage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"testing"
)

func mustInsert(t *testing.T, p *SlottedPage, data []byte) SlotID {
	t.Helper()

	id, err := p.Insert(data)
	if err != nil {
		t.Fatalf("insert record: %v", err)
	}

	return id
}

func assertRecord(t *testing.T, p *SlottedPage, id SlotID, want []byte) {
	t.Helper()

	got, err := p.Read(id)
	if err != nil {
		t.Fatalf("read slot %d: %v", id, err)
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("slot %d: got %q, want %q", id, got, want)
	}
}

func TestNewSlottedPage(t *testing.T) {
	p := NewSlottedPage(PageData)
	h := p.Header()

	if len(p.Bytes()) != PageSize {
		t.Fatalf("invalid page size: %d", len(p.Bytes()))
	}

	if h.Type != PageData {
		t.Fatalf("invalid page type: %d", h.Type)
	}

	if h.NextPage != InvalidPageNumber {
		t.Fatalf("invalid next page: %d", h.NextPage)
	}

	if h.SlotCount != 0 {
		t.Fatalf("invalid slot count: %d", h.SlotCount)
	}

	if h.FreeStart != PageHeaderSize {
		t.Fatalf("invalid free start: %d", h.FreeStart)
	}

	if h.FreeEnd != PageSize {
		t.Fatalf("invalid free end: %d", h.FreeEnd)
	}

	if p.FreeSpace() != PageSize-PageHeaderSize {
		t.Fatalf("invalid free space: %d", p.FreeSpace())
	}
}

func TestSlottedPageTypes(t *testing.T) {
	for _, pageType := range []PageType{PageData, PageCatalog} {
		t.Run(fmt.Sprint(pageType), func(t *testing.T) {
			p := NewSlottedPage(pageType)

			if p.Header().Type != pageType {
				t.Fatal("incorrect page type")
			}
		})
	}
}

func TestSlottedPageInsert(t *testing.T) {
	p := NewSlottedPage(PageData)
	record := []byte("hello world")

	id := mustInsert(t, p, record)

	if id != 0 {
		t.Fatalf("got slot %d, want 0", id)
	}

	h := p.Header()

	if h.SlotCount != 1 {
		t.Fatalf("got %d slots, want 1", h.SlotCount)
	}

	if int(h.FreeStart) != PageHeaderSize+SlotSize {
		t.Fatalf("invalid free start: %d", h.FreeStart)
	}

	if int(h.FreeEnd) != PageSize-len(record) {
		t.Fatalf("invalid free end: %d", h.FreeEnd)
	}

	wantFree := PageSize - PageHeaderSize - SlotSize - len(record)

	if p.FreeSpace() != wantFree {
		t.Fatalf("got free space %d, want %d", p.FreeSpace(), wantFree)
	}

	assertRecord(t, p, id, record)
}

func TestSlottedPageMultipleRecords(t *testing.T) {
	p := NewSlottedPage(PageData)

	records := [][]byte{
		[]byte("Alexander"),
		[]byte("John"),
		[]byte("A much longer variable-length record"),
		{0x00, 0x01, 0xFF, 0x00},
		[]byte("a"),
	}

	used := PageHeaderSize

	for i, record := range records {
		id := mustInsert(t, p, record)

		if id != SlotID(i) {
			t.Fatalf("got slot %d, want %d", id, i)
		}

		used += SlotSize + len(record)
	}

	for i, record := range records {
		assertRecord(t, p, SlotID(i), record)
	}

	if int(p.Header().SlotCount) != len(records) {
		t.Fatal("incorrect slot count")
	}

	if p.FreeSpace() != PageSize-used {
		t.Fatal("incorrect free space")
	}
}

func TestSlottedPageEmptyRecord(t *testing.T) {
	p := NewSlottedPage(PageData)
	before := bytes.Clone(p.Bytes())

	for _, record := range [][]byte{nil, {}} {
		_, err := p.Insert(record)

		if !errors.Is(err, ErrEmptyRecord) {
			t.Fatalf("got %v, want ErrEmptyRecord", err)
		}
	}

	if !bytes.Equal(before, p.Bytes()) {
		t.Fatal("failed insert modified page")
	}
}

func TestSlottedPageInvalidSlot(t *testing.T) {
	p := NewSlottedPage(PageData)

	if _, err := p.Read(0); !errors.Is(err, ErrInvalidSlot) {
		t.Fatalf("got %v, want ErrInvalidSlot", err)
	}

	mustInsert(t, p, []byte("record"))

	for _, id := range []SlotID{1, 100, 65535} {
		if _, err := p.Read(id); !errors.Is(err, ErrInvalidSlot) {
			t.Fatalf("slot %d: got %v, want ErrInvalidSlot", id, err)
		}

		if err := p.Delete(id); !errors.Is(err, ErrInvalidSlot) {
			t.Fatalf("delete slot %d: got %v, want ErrInvalidSlot", id, err)
		}
	}
}

func TestSlottedPageDelete(t *testing.T) {
	p := NewSlottedPage(PageData)

	first := mustInsert(t, p, []byte("first"))
	second := mustInsert(t, p, []byte("second"))
	third := mustInsert(t, p, []byte("third"))

	freeBefore := p.FreeSpace()

	if err := p.Delete(second); err != nil {
		t.Fatalf("delete record: %v", err)
	}

	if _, err := p.Read(second); !errors.Is(err, ErrRecordDeleted) {
		t.Fatalf("got %v, want ErrRecordDeleted", err)
	}

	// Other records must remain unchanged.
	assertRecord(t, p, first, []byte("first"))
	assertRecord(t, p, third, []byte("third"))

	// Slot IDs must remain stable.
	if p.Header().SlotCount != 3 {
		t.Fatal("delete changed slot count")
	}

	// Without compaction, deleted space is not reclaimed.
	if p.FreeSpace() != freeBefore {
		t.Fatal("delete unexpectedly changed free space")
	}

	slot, err := p.readSlot(second)
	if err != nil {
		t.Fatal(err)
	}

	if slot != (Slot{}) {
		t.Fatal("deleted slot was not cleared")
	}
}

func TestSlottedPageDoubleDelete(t *testing.T) {
	p := NewSlottedPage(PageData)
	id := mustInsert(t, p, []byte("record"))

	if err := p.Delete(id); err != nil {
		t.Fatal(err)
	}

	if err := p.Delete(id); !errors.Is(err, ErrRecordDeleted) {
		t.Fatalf("got %v, want ErrRecordDeleted", err)
	}
}

func TestSlottedPageInsertAfterDelete(t *testing.T) {
	p := NewSlottedPage(PageData)

	first := mustInsert(t, p, []byte("first"))
	second := mustInsert(t, p, []byte("second"))

	if err := p.Delete(first); err != nil {
		t.Fatal(err)
	}

	third := mustInsert(t, p, []byte("third"))

	// Deleted slots are not reused yet.
	if third != 2 {
		t.Fatalf("got slot %d, want 2", third)
	}

	assertRecord(t, p, second, []byte("second"))
	assertRecord(t, p, third, []byte("third"))

	if _, err := p.Read(first); !errors.Is(err, ErrRecordDeleted) {
		t.Fatalf("got %v, want ErrRecordDeleted", err)
	}
}

func TestSlottedPageExactFit(t *testing.T) {
	p := NewSlottedPage(PageData)

	maxSize := PageSize - PageHeaderSize - SlotSize
	record := bytes.Repeat([]byte{0xAB}, maxSize)

	id := mustInsert(t, p, record)

	if p.FreeSpace() != 0 {
		t.Fatalf("got free space %d, want 0", p.FreeSpace())
	}

	h := p.Header()

	if h.FreeStart != h.FreeEnd {
		t.Fatal("free space boundaries must meet")
	}

	assertRecord(t, p, id, record)

	_, err := p.Insert([]byte("x"))
	if !errors.Is(err, ErrPageFull) {
		t.Fatalf("got %v, want ErrPageFull", err)
	}
}

func TestSlottedPageOversizedRecord(t *testing.T) {
	p := NewSlottedPage(PageData)

	maxSize := PageSize - PageHeaderSize - SlotSize
	record := make([]byte, maxSize+1)

	before := bytes.Clone(p.Bytes())

	_, err := p.Insert(record)
	if !errors.Is(err, ErrPageFull) {
		t.Fatalf("got %v, want ErrPageFull", err)
	}

	if !bytes.Equal(before, p.Bytes()) {
		t.Fatal("failed insert modified page")
	}
}

func TestSlottedPageFill(t *testing.T) {
	p := NewSlottedPage(PageData)

	record := bytes.Repeat([]byte{0xCD}, 32)

	expected := (PageSize - PageHeaderSize) /
		(SlotSize + len(record))

	for i := 0; i < expected; i++ {
		id := mustInsert(t, p, record)

		if id != SlotID(i) {
			t.Fatalf("got slot %d, want %d", id, i)
		}
	}

	before := bytes.Clone(p.Bytes())

	if _, err := p.Insert(record); !errors.Is(err, ErrPageFull) {
		t.Fatalf("got %v, want ErrPageFull", err)
	}

	if !bytes.Equal(before, p.Bytes()) {
		t.Fatal("failed insert modified full page")
	}

	for i := 0; i < expected; i++ {
		assertRecord(t, p, SlotID(i), record)
	}
}

func TestSlottedPageSlotLayout(t *testing.T) {
	p := NewSlottedPage(PageData)

	first := []byte("hello")
	second := []byte("world!")

	id1 := mustInsert(t, p, first)
	id2 := mustInsert(t, p, second)

	slot1, err := p.readSlot(id1)
	if err != nil {
		t.Fatal(err)
	}

	slot2, err := p.readSlot(id2)
	if err != nil {
		t.Fatal(err)
	}

	if int(slot1.Offset) != PageSize-len(first) {
		t.Fatal("incorrect first record offset")
	}

	if int(slot2.Offset) != PageSize-len(first)-len(second) {
		t.Fatal("incorrect second record offset")
	}

	if int(slot1.Length) != len(first) {
		t.Fatal("incorrect first record length")
	}

	if int(slot2.Length) != len(second) {
		t.Fatal("incorrect second record length")
	}

	// Records grow backwards from the end of the page.
	if slot2.Offset+slot2.Length != slot1.Offset {
		t.Fatal("incorrect record layout")
	}
}

func TestSlottedPageReadReturnsCopy(t *testing.T) {
	p := NewSlottedPage(PageData)

	id := mustInsert(t, p, []byte("hello"))

	record, err := p.Read(id)
	if err != nil {
		t.Fatal(err)
	}

	record[0] = 'X'

	assertRecord(t, p, id, []byte("hello"))
}

func TestSlottedPageInsertCopiesInput(t *testing.T) {
	p := NewSlottedPage(PageData)

	record := []byte("hello")
	id := mustInsert(t, p, record)

	record[0] = 'X'

	assertRecord(t, p, id, []byte("hello"))
}

func TestLoadSlottedPage(t *testing.T) {
	original := NewSlottedPage(PageCatalog)

	first := mustInsert(t, original, []byte("first"))
	second := mustInsert(t, original, []byte("second"))
	third := mustInsert(t, original, []byte("third"))

	if err := original.Delete(second); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadSlottedPage(original.Bytes())
	if err != nil {
		t.Fatalf("load page: %v", err)
	}

	if loaded.Header() != original.Header() {
		t.Fatal("header changed after loading")
	}

	if !bytes.Equal(loaded.Bytes(), original.Bytes()) {
		t.Fatal("page bytes changed after loading")
	}

	assertRecord(t, loaded, first, []byte("first"))
	assertRecord(t, loaded, third, []byte("third"))

	if _, err := loaded.Read(second); !errors.Is(err, ErrRecordDeleted) {
		t.Fatalf("got %v, want ErrRecordDeleted", err)
	}

	fourth := mustInsert(t, loaded, []byte("fourth"))

	if fourth != 3 {
		t.Fatalf("got slot %d, want 3", fourth)
	}

	assertRecord(t, loaded, fourth, []byte("fourth"))
}

func TestLoadSlottedPageCopiesInput(t *testing.T) {
	p := NewSlottedPage(PageData)
	id := mustInsert(t, p, []byte("record"))

	raw := bytes.Clone(p.Bytes())

	loaded, err := LoadSlottedPage(raw)
	if err != nil {
		t.Fatal(err)
	}

	clear(raw)

	assertRecord(t, loaded, id, []byte("record"))
}

func TestLoadSlottedPageInvalidSize(t *testing.T) {
	for _, size := range []int{0, 1, PageSize - 1, PageSize + 1} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			_, err := LoadSlottedPage(make([]byte, size))

			if err == nil {
				t.Fatal("expected invalid page size error")
			}
		})
	}
}

func TestLoadSlottedPageCorruptedHeader(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*PageHeader)
	}{
		{
			name: "invalid slot count",
			mutate: func(h *PageHeader) {
				h.SlotCount = 100
			},
		},
		{
			name: "invalid free start",
			mutate: func(h *PageHeader) {
				h.FreeStart = 0
			},
		},
		{
			name: "free start exceeds free end",
			mutate: func(h *PageHeader) {
				h.FreeEnd = PageHeaderSize - 1
			},
		},
		{
			name: "free end exceeds page size",
			mutate: func(h *PageHeader) {
				h.FreeEnd = PageSize + 1
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewSlottedPage(PageData)
			h := p.Header()

			tt.mutate(&h)
			p.writeHeader(h)

			if _, err := LoadSlottedPage(p.Bytes()); err == nil {
				t.Fatal("expected corrupted header error")
			}
		})
	}
}

func TestSlottedPageCorruptedSlot(t *testing.T) {
	tests := []struct {
		name   string
		offset uint16
		length uint16
	}{
		{
			name:   "points into header",
			offset: 0,
			length: 10,
		},
		{
			name:   "points outside page",
			offset: PageSize,
			length: 10,
		},
		{
			name:   "record exceeds page boundary",
			offset: PageSize - 1,
			length: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewSlottedPage(PageData)
			id := mustInsert(t, p, []byte("record"))

			pos := slotOffset(id)

			binary.LittleEndian.PutUint16(
				p.Bytes()[pos:pos+2], tt.offset,
			)

			binary.LittleEndian.PutUint16(
				p.Bytes()[pos+2:pos+4], tt.length,
			)

			if _, err := p.Read(id); err == nil {
				t.Fatal("expected corrupted slot error")
			}
		})
	}
}

func FuzzSlottedPage(f *testing.F) {
	f.Add([]byte("hello"))
	f.Add([]byte{0x00, 0xFF, 0x01})
	f.Add([]byte{})
	f.Add(make([]byte, PageSize))

	f.Fuzz(func(t *testing.T, record []byte) {
		p := NewSlottedPage(PageData)

		id, err := p.Insert(record)

		if len(record) == 0 {
			if !errors.Is(err, ErrEmptyRecord) {
				t.Fatalf("expected ErrEmptyRecord, got %v", err)
			}
			return
		}

		maxSize := PageSize - PageHeaderSize - SlotSize

		if len(record) > maxSize {
			if !errors.Is(err, ErrPageFull) {
				t.Fatalf("expected ErrPageFull, got %v", err)
			}
			return
		}

		if err != nil {
			t.Fatal(err)
		}

		assertRecord(t, p, id, record)

		loaded, err := LoadSlottedPage(p.Bytes())
		if err != nil {
			t.Fatal(err)
		}

		assertRecord(t, loaded, id, record)

		if err := loaded.Delete(id); err != nil {
			t.Fatal(err)
		}

		if _, err := loaded.Read(id); !errors.Is(err, ErrRecordDeleted) {
			t.Fatalf("expected ErrRecordDeleted, got %v", err)
		}
	})
}
func BenchmarkSlottedPageNew(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = NewSlottedPage(PageData)
	}
}

func BenchmarkSlottedPageInsert(b *testing.B) {
	for _, size := range []int{16, 64, 256, 1024} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			record := make([]byte, size)
			p := NewSlottedPage(PageData)

			b.ReportAllocs()
			b.SetBytes(int64(size))
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				if p.FreeSpace() < size+SlotSize {
					p = NewSlottedPage(PageData)
				}

				if _, err := p.Insert(record); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkSlottedPageRead(b *testing.B) {
	for _, size := range []int{16, 64, 256, 1024} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			p := NewSlottedPage(PageData)

			id, err := p.Insert(make([]byte, size))
			if err != nil {
				b.Fatal(err)
			}

			b.ReportAllocs()
			b.SetBytes(int64(size))
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				if _, err := p.Read(id); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkSlottedPageLoad(b *testing.B) {
	p := NewSlottedPage(PageData)

	if _, err := p.Insert(make([]byte, 256)); err != nil {
		b.Fatal(err)
	}

	raw := p.Bytes()

	b.ReportAllocs()
	b.SetBytes(PageSize)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := LoadSlottedPage(raw); err != nil {
			b.Fatal(err)
		}
	}
}
