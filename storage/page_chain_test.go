package storage

import (
	shared "beeDB"
	"bytes"
	"errors"
	"io"
	"os"
	"slices"
	"testing"
)

func newDataChain(t testing.TB, n int) *os.File {
	t.Helper()
	f := newPagerFile(t)
	for i := 1; i <= n; i++ {
		id, err := AllocPage(f, PageData)
		if err != nil {
			t.Fatal(err)
		}
		if i > 1 {
			if err := SetNextPage(f, id-1, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	return f
}

// Bypass SetNextPage to simulate a damaged file.
func forceLink(t *testing.T, f *os.File, from, to shared.PageID) {
	t.Helper()
	p, err := ReadSlottedPage(f, from)
	if err != nil {
		t.Fatal(err)
	}
	h := p.Header()
	h.NextPage = to
	p.writeHeader(h)
	if err := WriteSlottedPage(f, from, p); err != nil {
		t.Fatal(err)
	}
}

func TestChainOrder(t *testing.T) {
	f := newDataChain(t, 3)
	check := func(start shared.PageID, want ...shared.PageID) {
		t.Helper()
		got, err := ChainPages(f, start, PageData)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("chain %v, %v, want %v", got, err, want)
		}
		last, err := FindLastPageInChain(f, start)
		if err != nil || last != want[len(want)-1] {
			t.Fatalf("tail %d: %v", last, err)
		}
	}
	check(1, 1, 2, 3)
	check(3, 3)
	if err := SetNextPage(f, 2, InvalidPageNumber); err != nil {
		t.Fatal(err)
	}
	check(1, 1, 2)
	if err := SetNextPage(f, 3, 1); err != nil {
		t.Fatal(err)
	}
	check(3, 3, 1, 2)
}

func TestChainRejectLink(t *testing.T) {
	f := newDataChain(t, 3)
	for _, tt := range []struct {
		name     string
		from, to shared.PageID
	}{
		{"self", 1, 1}, {"indirect cycle", 3, 1}, {"back edge", 2, 1}, {"missing", 1, 4}, {"wrong type", 1, 0}, {"missing source", 4, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			before, err := os.ReadFile(f.Name())
			if err != nil {
				t.Fatal(err)
			}
			if err := SetNextPage(f, tt.from, tt.to); err == nil {
				t.Error("accepted invalid link")
			}
			after, err := os.ReadFile(f.Name())
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Error("changed file on invalid link")
			}
		})
	}
}

func TestChainCorruption(t *testing.T) {
	for _, tt := range []struct {
		name string
		next shared.PageID
	}{
		{"cycle", 2}, {"self", 3}, {"wrong type", 0}, {"missing", 99},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newDataChain(t, 3)
			forceLink(t, f, 3, tt.next)
			if ids, err := ChainPages(f, 1, PageData); err == nil || ids != nil {
				t.Errorf("returned %v, %v", ids, err)
			}
			if _, err := FindLastPageInChain(f, 1); err == nil {
				t.Error("accepted damaged chain")
			}
			id, err := AllocPage(f, PageData)
			if err != nil {
				t.Fatal(err)
			}
			if err := SetNextPage(f, id, 1); err == nil {
				t.Error("linked to damaged chain")
			}
		})
	}
}

func TestChainTruncated(t *testing.T) {
	f := newDataChain(t, 2)
	if err := f.Truncate(PageOffset(2) + PageHeaderSize); err != nil {
		t.Fatal(err)
	}
	if _, err := ChainPages(f, 1, PageData); !errors.Is(err, io.EOF) {
		t.Fatalf("short page: %v", err)
	}
}

func BenchmarkChainTail(b *testing.B) {
	f := newDataChain(b, 256)
	b.ReportAllocs()
	for b.Loop() {
		if id, err := FindLastPageInChain(f, 1); err != nil || id != 256 {
			b.Fatalf("tail %d: %v", id, err)
		}
	}
}

func TestChainBoundaries(t *testing.T) {
	f := newDataChain(t, 2)
	if ids, err := ChainPages(f, InvalidPageNumber, PageData); err != nil || len(ids) != 0 {
		t.Fatalf("empty chain: %v, %v", ids, err)
	}
	if _, err := FindLastPageInChain(f, InvalidPageNumber); !errors.Is(err, ErrInvalidPageID) {
		t.Fatalf("empty tail: %v", err)
	}
	if _, err := ChainPages(f, 0, PageData); err == nil {
		t.Fatal("accepted wrong start type")
	}
	if err := SetNextPage(f, 2, 1); !errors.Is(err, ErrPageCycle) {
		t.Fatalf("cycle: %v", err)
	}
	if err := UpdatePageCount(f, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := ChainPages(f, 1, PageData); !errors.Is(err, ErrInvalidPageID) {
		t.Fatalf("unallocated page: %v", err)
	}
	if err := SetNextPage(f, 2, InvalidPageNumber); !errors.Is(err, ErrInvalidPageID) {
		t.Fatalf("unallocated source: %v", err)
	}
}

func TestChainBadHeader(t *testing.T) {
	f := newDataChain(t, 2)
	if err := WritePage(f, 2, make([]byte, PageSize)); err != nil {
		t.Fatal(err)
	}
	if _, err := FindLastPageInChain(f, 1); !errors.Is(err, ErrInvalidPageHeader) {
		t.Fatalf("invalid header: %v", err)
	}
	if err := SetNextPage(f, 2, 1); !errors.Is(err, ErrInvalidPageHeader) {
		t.Fatalf("invalid source: %v", err)
	}
	if err := SetNextPage(f, 1, InvalidPageNumber); err != nil {
		t.Fatal(err)
	}
	if last, err := FindLastPageInChain(f, 1); err != nil || last != 1 {
		t.Fatalf("detached tail: %d, %v", last, err)
	}
}

func TestChainNilFile(t *testing.T) {
	if _, err := ChainPages(nil, 0, PageCatalog); !errors.Is(err, shared.ErrInvalidFile) {
		t.Fatal(err)
	}
	if _, err := FindLastPageInChain(nil, 0); !errors.Is(err, shared.ErrInvalidFile) {
		t.Fatal(err)
	}
	if err := SetNextPage(nil, 0, 1); !errors.Is(err, shared.ErrInvalidFile) {
		t.Fatal(err)
	}
}
