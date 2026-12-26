package storage

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPageHeaderLayout(t *testing.T) {
	h := PageHeader{
		Type: PageCatalog, NextPage: 0x12345678,
		SlotCount: 0x0102, FreeStart: 0x0418, FreeEnd: 0x0fed,
	}
	want := [16]byte{
		1, 0, 0, 0, 0x78, 0x56, 0x34, 0x12,
		2, 1, 0x18, 4, 0xed, 0x0f, 0, 0,
	}
	var buf [PageHeaderSize]byte
	buf[14], buf[15] = 0xff, 0xff
	encodePageHeader(buf[:], h)
	if buf != want {
		t.Fatalf("encoded %x, want %x", buf, want)
	}
	got, err := decodePageHeader(buf[:])
	if err != nil || got != h {
		t.Fatalf("decoded %+v, %v, want %+v", got, err, h)
	}
}

func TestDecodePageHeaderSize(t *testing.T) {
	for _, n := range []int{0, PageHeaderSize - 1, PageHeaderSize + 1} {
		if _, err := decodePageHeader(make([]byte, n)); !errors.Is(err, ErrInvalidPageHeader) {
			t.Errorf("size %d: got %v", n, err)
		}
	}
}

func TestPageHeaderValidate(t *testing.T) {
	for _, tt := range []struct {
		name   string
		header PageHeader
		valid  bool
	}{
		{"empty", PageHeader{PageData, InvalidPageNumber, 0, 16, 4096}, true},
		{"full", PageHeader{PageCatalog, 42, 1, 20, 20}, true},
		{"all slots deleted", PageHeader{PageData, InvalidPageNumber, 1020, 4096, 4096}, true},
		{"unknown type", PageHeader{2, InvalidPageNumber, 0, 16, 4096}, false},
		{"uint16 wrap", PageHeader{PageData, InvalidPageNumber, 16384, 16, 4096}, false},
		{"overlap", PageHeader{PageCatalog, InvalidPageNumber, 2, 24, 23}, false},
		{"past page", PageHeader{PageData, InvalidPageNumber, 0, 16, 4097}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.header.Validate()
			if tt.valid && err != nil {
				t.Fatal(err)
			}
			if !tt.valid && !errors.Is(err, ErrInvalidPageHeader) {
				t.Fatalf("got %v, want invalid header", err)
			}
		})
	}
}

func TestRejectUnknownPageType(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "pages.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p := NewSlottedPage(PageCatalog)
	if err := WriteSlottedPage(f, 0, p); err != nil {
		t.Fatal(err)
	}
	original := bytes.Clone(p.Bytes())
	p.Bytes()[0] = 0xff
	if _, err := LoadSlottedPage(p.Bytes()); !errors.Is(err, ErrInvalidPageHeader) {
		t.Fatalf("load: got %v, want invalid header", err)
	}
	if err := WriteSlottedPage(f, 0, p); !errors.Is(err, ErrInvalidPageHeader) {
		t.Fatalf("write: got %v, want invalid header", err)
	}
	got := make([]byte, PageSize)
	if err := ReadPage(f, 0, got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatal("invalid write changed stored page")
	}
}

func BenchmarkPageHeader(b *testing.B) {
	h := NewSlottedPage(PageData).Header()
	var buf [PageHeaderSize]byte
	encodePageHeader(buf[:], h)
	b.Run("encode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			encodePageHeader(buf[:], h)
		}
	})
	b.Run("decode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			decodePageHeader(buf[:])
		}
	})
	b.Run("validate", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			h.Validate()
		}
	})
}
