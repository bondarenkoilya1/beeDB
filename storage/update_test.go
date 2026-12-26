package storage

import (
	"bytes"
	"errors"
	"testing"
)

func TestUpdateInPlace(t *testing.T) {
	p := NewSlottedPage(PageData)
	a := mustInsert(t, p, []byte("first"))
	b := mustInsert(t, p, []byte("middle"))
	c := mustInsert(t, p, []byte("last"))
	before := p.Header()
	if err := p.Update(a, []byte("FIRST")); err != nil {
		t.Fatal(err)
	}
	if err := p.Update(b, []byte("mid")); err != nil {
		t.Fatal(err)
	}
	if p.Header() != before {
		t.Fatal("interior update changed free space or page metadata")
	}
	if err := p.Update(c, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if got := p.FreeSpace(); got != int(before.FreeEnd-before.FreeStart)+3 {
		t.Fatalf("free space after boundary shrink: %d", got)
	}
	if err := p.Compact(); err != nil {
		t.Fatal(err)
	}
	if p.Header().FreeEnd != before.FreeEnd+6 {
		t.Fatal("compact failed to reclaim interior gap")
	}
	assertRecord(t, p, a, []byte("FIRST"))
	assertRecord(t, p, b, []byte("mid"))
	assertRecord(t, p, c, []byte("x"))
}

func TestUpdateGrowExactFit(t *testing.T) {
	f := newPagerFile(t)
	next, err := AllocPage(f, PageCatalog)
	if err != nil {
		t.Fatal(err)
	}
	p := NewSlottedPage(PageCatalog)
	h := p.Header()
	h.NextPage = next
	p.writeHeader(h)
	a := mustInsert(t, p, []byte("a"))
	removed := mustInsert(t, p, bytes.Repeat([]byte{7}, PayloadSize-4*SlotSize-3))
	target := mustInsert(t, p, []byte("b"))
	c := mustInsert(t, p, []byte("c"))
	if err := p.Delete(removed); err != nil {
		t.Fatal(err)
	}
	want := bytes.Repeat([]byte{42}, PayloadSize-4*SlotSize-2)
	before := bytes.Clone(p.Bytes())
	if err := p.Update(target, make([]byte, len(want)+1)); !errors.Is(err, ErrPageFull) {
		t.Fatalf("oversized update: %v", err)
	}
	if !bytes.Equal(before, p.Bytes()) {
		t.Fatal("failed growth changed page")
	}
	if err := p.Update(target, want); err != nil {
		t.Fatal(err)
	}
	if p.FreeSpace() != 0 {
		t.Fatal("expected exact fit")
	}
	if err := WriteSlottedPage(f, CatalogRootPage, p); err != nil {
		t.Fatal(err)
	}
	loaded, err := ReadSlottedPage(f, CatalogRootPage)
	if err != nil {
		t.Fatal(err)
	}
	h = loaded.Header()
	if h.NextPage != next || h.Type != PageCatalog || h.SlotCount != 4 {
		t.Fatalf("changed metadata: %+v", h)
	}
	assertRecord(t, loaded, a, []byte("a"))
	assertRecord(t, loaded, target, want)
	assertRecord(t, loaded, c, []byte("c"))
	if _, err := loaded.Read(removed); !errors.Is(err, ErrRecordDeleted) {
		t.Fatal(err)
	}
}

func TestUpdateErrors(t *testing.T) {
	p := NewSlottedPage(PageData)
	a := mustInsert(t, p, []byte("first"))
	b := mustInsert(t, p, []byte("second"))
	if err := p.Delete(b); err != nil {
		t.Fatal(err)
	}
	check := func(id SlotID, data []byte, want error) {
		t.Helper()
		before := bytes.Clone(p.Bytes())
		if err := p.Update(id, data); !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
		if !bytes.Equal(before, p.Bytes()) {
			t.Fatal("failed update changed page")
		}
	}
	check(a, nil, ErrEmptyRecord)
	check(b, []byte("deleted"), ErrRecordDeleted)
	check(2, []byte("missing"), ErrInvalidSlot)
	check(a, make([]byte, 65536), ErrPageFull)
	p.writeSlot(b, Slot{Offset: PageSize - 2, Length: 2})
	check(a, []byte("short"), ErrCorruptSlot)
	check(a, []byte("longer"), ErrCorruptSlot)
	p.writeSlot(a, Slot{Offset: 65535, Length: 2})
	check(a, []byte("x"), ErrCorruptSlot)
	clear(p.Bytes())
	check(a, []byte("x"), ErrInvalidPageHeader)
}
