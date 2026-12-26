package storage

import (
	shared "beeDB"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestHeaderRoundTrip(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := WriteHeader(f); err != nil {
		t.Fatal(err)
	}
	got, err := ReadHeader(f)
	if err != nil {
		t.Fatal(err)
	}
	want := Header{Magic: "beeDB\x00\x00\x00", PageSize: 4096, PageCount: 1, CatalogRoot: 0, Version: 1}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if err := WriteSlottedPage(f, 0, NewSlottedPage(PageCatalog)); err != nil {
		t.Fatal(err)
	}
	if _, err := AllocPage(f, PageData); err != nil {
		t.Fatal(err)
	}
	if err := ValidateHeader(f); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidHeader(t *testing.T) {
	const size = HeaderSize + PageSize
	for _, tt := range []struct {
		name   string
		offset int
		value  uint32
		size   int64
	}{
		{"empty", 0, 0, 0},
		{"short", 0, 0, HeaderSize - 1},
		{"magic", 0, 0, size},
		{"magic padding", 4, 0x0142, size},
		{"page size", 8, 8192, size},
		{"zero pages", 12, 0, HeaderSize},
		{"large count", 12, 1 << 20, HeaderSize},
		{"wrong root in range", 16, 1, size + PageSize},
		{"unsupported version", 20, 2, size},
		{"partial page", 12, 1, size - 1},
		{"extra byte", 12, 1, size + 1},
		{"extra page", 12, 1, size + PageSize},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f, err := os.Create(filepath.Join(t.TempDir(), "test.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := WriteHeader(f); err != nil {
				t.Fatal(err)
			}
			if tt.offset == 16 {
				if err := UpdatePageCount(f, 2); err != nil {
					t.Fatal(err)
				}
			}
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], tt.value)
			if _, err := f.WriteAt(b[:], int64(tt.offset)); err != nil {
				t.Fatal(err)
			}
			if err := f.Truncate(tt.size); err != nil {
				t.Fatal(err)
			}
			if err := ValidateHeader(f); !errors.Is(err, shared.ErrInvalidFile) {
				t.Fatalf("want invalid file, got %v", err)
			}
		})
	}
}
