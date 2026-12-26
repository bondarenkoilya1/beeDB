package storage

import (
	"bytes"
	"errors"
	"testing"
)

func TestCompactRoundTrip(t *testing.T) {
	f := newPagerFile(t)
	p := NewSlottedPage(PageCatalog)
	h := p.Header()
	next, err := AllocPage(f, PageCatalog)
	if err != nil {
		t.Fatal(err)
	}
	h.NextPage = next
	p.writeHeader(h)
	a := mustInsert(t, p, []byte("first"))
	b := mustInsert(t, p, []byte("deleted"))
	c := mustInsert(t, p, []byte("last"))
	if err := p.Delete(b); err != nil {
		t.Fatal(err)
	}
	want := p.Header()
	want.FreeEnd += uint16(len("deleted"))
	if err := p.Compact(); err != nil {
		t.Fatal(err)
	}
	if got := p.Header(); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if !bytes.Equal(p.Bytes()[want.FreeStart:want.FreeEnd], make([]byte, p.FreeSpace())) {
		t.Fatal("stale bytes in free space")
	}
	before := bytes.Clone(p.Bytes())
	if err := p.Compact(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(p.Bytes(), before) {
		t.Fatal("second compaction changed page")
	}
	if err := WriteSlottedPage(f, 0, p); err != nil {
		t.Fatal(err)
	}
	loaded, err := ReadSlottedPage(f, 0)
	if err != nil {
		t.Fatal(err)
	}
	assertRecord(t, loaded, a, []byte("first"))
	assertRecord(t, loaded, c, []byte("last"))
	if _, err := loaded.Read(b); !errors.Is(err, ErrRecordDeleted) {
		t.Fatal(err)
	}
	if id := mustInsert(t, loaded, []byte("new")); id != 3 {
		t.Fatalf("new ID %d", id)
	}
}

func TestCompactEmptyAndDeleted(t *testing.T) {
	p := NewSlottedPage(PageData)
	if err := p.Compact(); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		id := mustInsert(t, p, []byte("data"))
		if err := p.Delete(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Compact(); err != nil {
		t.Fatal(err)
	}
	if p.FreeSpace() != PayloadSize-3*SlotSize {
		t.Fatalf("free space %d", p.FreeSpace())
	}
	for id := SlotID(0); id < 3; id++ {
		if _, err := p.Read(id); !errors.Is(err, ErrRecordDeleted) {
			t.Fatalf("slot %d: %v", id, err)
		}
	}
}

func TestInsertCompactsOnDemand(t *testing.T) {
	p := NewSlottedPage(PageData)
	id := mustInsert(t, p, bytes.Repeat([]byte{1}, PayloadSize-2*SlotSize-8))
	keep := mustInsert(t, p, []byte("survivor"))
	if err := p.Delete(id); err != nil {
		t.Fatal(err)
	}
	before := bytes.Clone(p.Bytes())
	space := PayloadSize - 3*SlotSize - 8
	if _, err := p.Insert(make([]byte, space+1)); !errors.Is(err, ErrPageFull) {
		t.Fatal(err)
	}
	if !bytes.Equal(p.Bytes(), before) {
		t.Fatal("failed insert changed page")
	}
	data := bytes.Repeat([]byte{2}, space)
	next := mustInsert(t, p, data)
	if next != 2 || p.FreeSpace() != 0 {
		t.Fatalf("slot %d, free %d", next, p.FreeSpace())
	}
	assertRecord(t, p, keep, []byte("survivor"))
	assertRecord(t, p, next, data)
}

func TestCompactRejectCorruption(t *testing.T) {
	for _, tt := range []struct {
		name string
		slot Slot
	}{
		{"overlap", Slot{PageSize - 5, 3}},
		{"inside free space", Slot{20, 1}},
		{"past end", Slot{PageSize - 1, 2}},
		{"overflow", Slot{65535, 65535}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p := NewSlottedPage(PageData)
			mustInsert(t, p, []byte("abcd"))
			id := mustInsert(t, p, []byte("efgh"))
			p.writeSlot(id, tt.slot)
			before := bytes.Clone(p.Bytes())
			if err := p.Compact(); !errors.Is(err, ErrCorruptSlot) {
				t.Fatalf("compact: %v", err)
			}
			if _, err := p.Insert(make([]byte, p.FreeSpace())); !errors.Is(err, ErrCorruptSlot) {
				t.Fatalf("insert: %v", err)
			}
			if !bytes.Equal(before, p.Bytes()) {
				t.Fatal("damaged page modified")
			}
		})
	}
	p := NewSlottedPage(PageData)
	clear(p.Bytes())
	if err := p.Compact(); !errors.Is(err, ErrInvalidPageHeader) {
		t.Fatal(err)
	}
}

// Exercise every bit position, including adjacent slots in the same word.
func TestCompactSlotBoundaries(t *testing.T) {
	for padding := 0; padding < 64; padding++ {
		p := NewSlottedPage(PageData)
		right := bytes.Repeat([]byte{1}, 64+padding)
		left := bytes.Repeat([]byte{2}, 129)
		a := mustInsert(t, p, right)
		b := mustInsert(t, p, left)
		if err := p.Compact(); err != nil {
			t.Fatalf("padding %d: adjacent records rejected: %v", padding, err)
		}
		assertRecord(t, p, a, right)
		assertRecord(t, p, b, left)

		// Extend the left record one byte into its neighbor.
		slot, err := p.readSlot(b)
		if err != nil {
			t.Fatal(err)
		}
		slot.Length++
		p.writeSlot(b, slot)
		before := bytes.Clone(p.Bytes())
		if err := p.Compact(); !errors.Is(err, ErrCorruptSlot) {
			t.Fatalf("padding %d: overlap: %v", padding, err)
		}
		if err := p.Update(a, make([]byte, PageSize)); !errors.Is(err, ErrCorruptSlot) {
			t.Fatalf("padding %d: corruption masked by page full: %v", padding, err)
		}
		if !bytes.Equal(p.Bytes(), before) {
			t.Fatalf("padding %d: damaged page modified", padding)
		}
	}
}
