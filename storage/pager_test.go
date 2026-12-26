package storage

import (
	shared "beeDB"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func newPagerFile(t testing.TB) *os.File {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "pages.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	if err := WriteHeader(f); err != nil {
		t.Fatal(err)
	}
	if err := WriteSlottedPage(f, CatalogRootPage, NewSlottedPage(PageCatalog)); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestPageOffset(t *testing.T) {
	for _, tt := range []struct {
		id   shared.PageID
		want int64
	}{
		{0, 512}, {1, 4608}, {2, 8704}, {1 << 20, 4294967808},
	} {
		if got := PageOffset(tt.id); got != tt.want {
			t.Errorf("page %d: offset %d, want %d", tt.id, got, tt.want)
		}
	}
}

func TestPageIO(t *testing.T) {
	f := newPagerFile(t)
	for range 2 {
		if _, err := AllocPage(f, PageData); err != nil {
			t.Fatal(err)
		}
	}
	// Compare the entire file independently of the pager's offset calculation.
	want, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(37, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	record := bytes.Repeat([]byte{0xab, 0xcd}, PageSize/2)
	copy(want[HeaderSize+PageSize:], record)
	if err := WritePage(f, 1, record); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, PageSize)
	if err := ReadPage(f, 1, got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, record) {
		t.Fatal("read returned different data")
	}
	if pos, err := f.Seek(0, io.SeekCurrent); err != nil || pos != 37 {
		t.Fatalf("file position %d, %v", pos, err)
	}
	data, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, want) {
		t.Fatal("write changed bytes outside the target page or missed its offset")
	}
}

func TestPageIOInvalidArguments(t *testing.T) {
	f := newPagerFile(t)
	buf := make([]byte, PageSize)
	for name, op := range map[string]func(*os.File, shared.PageID, []byte) error{"read": ReadPage, "write": WritePage} {
		t.Run(name, func(t *testing.T) {
			if err := op(nil, 0, buf); !errors.Is(err, shared.ErrInvalidFile) {
				t.Fatalf("nil file: %v", err)
			}
			for _, n := range []int{0, PageSize - 1, PageSize + 1} {
				if err := op(f, 0, make([]byte, n)); err == nil {
					t.Errorf("accepted buffer size %d", n)
				}
			}
			if err := op(f, InvalidPageNumber, buf); !errors.Is(err, ErrInvalidPageID) {
				t.Fatalf("reserved ID: %v", err)
			}
		})
	}
	if err := WriteSlottedPage(f, 0, nil); err == nil {
		t.Fatal("accepted nil page")
	}
	if err := WriteSlottedPage(f, 0, &SlottedPage{}); err == nil {
		t.Fatal("accepted uninitialized page")
	}
	if err := ValidateHeader(f); err != nil {
		t.Fatal(err)
	}
}

func TestPageReadErrors(t *testing.T) {
	f := newPagerFile(t)
	buf := make([]byte, PageSize)
	if err := ReadPage(f, 1, buf); !errors.Is(err, io.EOF) {
		t.Fatalf("missing page: %v", err)
	}
	if err := WritePage(f, 0, buf); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSlottedPage(f, 0); !errors.Is(err, ErrInvalidPageHeader) {
		t.Fatalf("corrupt header: %v", err)
	}
	if err := f.Truncate(HeaderSize + PageSize - 1); err != nil {
		t.Fatal(err)
	}
	if p, err := ReadSlottedPage(f, 0); p != nil || !errors.Is(err, io.EOF) {
		t.Fatalf("truncated page: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := ReadPage(f, 0, buf); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("closed read: %v", err)
	}
	if err := WritePage(f, 0, buf); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("closed write: %v", err)
	}
}

func TestAllocPageReopen(t *testing.T) {
	f := newPagerFile(t)
	for i, typ := range []PageType{PageData, PageCatalog, PageData} {
		id, err := AllocPage(f, typ)
		if err != nil || id != shared.PageID(i+1) {
			t.Fatalf("page %d: got %d, %v", i+1, id, err)
		}
		p, err := ReadSlottedPage(f, id)
		if err != nil {
			t.Fatal(err)
		}
		if p.Header() != NewSlottedPage(typ).Header() {
			t.Fatalf("page %d: %+v", id, p.Header())
		}
		mustInsert(t, p, []byte(fmt.Sprintf("page %d", id)))
		if err := WriteSlottedPage(f, id, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := os.Open(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := ValidateHeader(reopened); err != nil {
		t.Fatal(err)
	}
	if count, err := GetPageCount(reopened); err != nil || count != 4 {
		t.Fatalf("page count %d, %v", count, err)
	}
	for id := shared.PageID(1); id <= 3; id++ {
		p, err := ReadSlottedPage(reopened, id)
		if err != nil {
			t.Fatal(err)
		}
		assertRecord(t, p, 0, []byte(fmt.Sprintf("page %d", id)))
	}
}

func TestAllocPageRejected(t *testing.T) {
	if _, err := AllocPage(nil, PageData); !errors.Is(err, shared.ErrInvalidFile) {
		t.Fatalf("nil file: %v", err)
	}
	for _, tt := range []struct {
		name     string
		count    uint32
		typ      PageType
		readOnly bool
	}{
		{"zero count", 0, PageData, false},
		{"page limit", uint32(InvalidPageNumber), PageData, false},
		{"unknown type", 1, 99, false},
		{"read only", 1, PageData, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newPagerFile(t)
			if err := UpdatePageCount(f, tt.count); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(f.Name())
			if err != nil {
				t.Fatal(err)
			}
			if tt.readOnly {
				f, err = os.Open(f.Name())
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
			}
			if _, err := AllocPage(f, tt.typ); err == nil {
				t.Fatal("expected allocation failure")
			}
			after, err := os.ReadFile(f.Name())
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("rejected allocation modified file")
			}
		})
	}
	f := newPagerFile(t)
	if err := f.Truncate(0); err != nil {
		t.Fatal(err)
	}
	if _, err := AllocPage(f, PageData); !errors.Is(err, io.EOF) {
		t.Fatalf("missing header: %v", err)
	}
}

// Simulate interruption between WriteSlottedPage and UpdatePageCount.
func TestInterruptedAllocation(t *testing.T) {
	f := newPagerFile(t)
	if err := WriteSlottedPage(f, 1, NewSlottedPage(PageData)); err != nil {
		t.Fatal(err)
	}
	if err := ValidateHeader(f); !errors.Is(err, shared.ErrInvalidFile) {
		t.Fatalf("unaccounted page: %v", err)
	}
}

func BenchmarkPageIO(b *testing.B) {
	const pages = 256
	f := newPagerFile(b)
	for range pages {
		if _, err := AllocPage(f, PageData); err != nil {
			b.Fatal(err)
		}
	}
	buf := NewSlottedPage(PageData).Bytes()
	for _, tt := range []struct {
		name   string
		op     func(*os.File, shared.PageID, []byte) error
		stride int
	}{
		{"read-sequential", ReadPage, 1},
		{"read-strided", ReadPage, 97},
		{"write-sequential", WritePage, 1},
	} {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(PageSize)
			i := 0
			for b.Loop() {
				if err := tt.op(f, shared.PageID(i+1), buf); err != nil {
					b.Fatal(err)
				}
				i = (i + tt.stride) % pages
			}
		})
	}
}
