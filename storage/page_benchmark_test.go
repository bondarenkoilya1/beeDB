package storage

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

// Restore the same page before each operation so shrinking, deleting and
// compacting don't change the workload on subsequent iterations.
// Reset measures the copy included in each result.
func BenchmarkPageMutation(b *testing.B) {
	for _, size := range []int{16, 64, 256} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			full := NewSlottedPage(PageData)
			record := bytes.Repeat([]byte{1}, size)
			count := PayloadSize / (size + SlotSize)
			for range count {
				if _, err := full.Insert(record); err != nil {
					b.Fatal(err)
				}
			}
			fragmented, err := LoadSlottedPage(full.Bytes())
			if err != nil {
				b.Fatal(err)
			}
			for i := 0; i < count; i += 2 {
				if err := fragmented.Delete(SlotID(i)); err != nil {
					b.Fatal(err)
				}
			}
			packed, err := LoadSlottedPage(fragmented.Bytes())
			if err != nil {
				b.Fatal(err)
			}
			if err := packed.Compact(); err != nil {
				b.Fatal(err)
			}

			// The same insert needs compaction on only one of these two pages.
			if fragmented.FreeSpace() >= size+SlotSize || packed.FreeSpace() < size+SlotSize {
				b.Fatal("invalid insertion workload")
			}
			same := bytes.Repeat([]byte{2}, size)
			shorter := same[:size/2]
			longer := bytes.Repeat([]byte{3}, size*2)
			for _, tc := range []struct {
				name   string
				source *SlottedPage
				op     func(*SlottedPage) error
				want   error
			}{
				{"Reset", full, func(*SlottedPage) error { return nil }, nil},
				{"Delete", full, func(p *SlottedPage) error { return p.Delete(1) }, nil},
				{"UpdateSame", full, func(p *SlottedPage) error { return p.Update(1, same) }, nil},
				{"UpdateShrink", full, func(p *SlottedPage) error { return p.Update(1, shorter) }, nil},
				{"UpdateGrow", fragmented, func(p *SlottedPage) error { return p.Update(1, longer) }, nil},
				{"UpdateFull", full, func(p *SlottedPage) error { return p.Update(1, longer) }, ErrPageFull},
				{"Compact", fragmented, func(p *SlottedPage) error { return p.Compact() }, nil},
				{"InsertAfterDelete", fragmented, func(p *SlottedPage) error { _, err := p.Insert(record); return err }, nil},
				{"InsertAfterCompact", packed, func(p *SlottedPage) error { _, err := p.Insert(record); return err }, nil},
			} {
				b.Run(tc.name, func(b *testing.B) {
					p := NewSlottedPage(PageData)
					b.ReportAllocs()
					for b.Loop() {
						copy(p.Bytes(), tc.source.Bytes())
						if err := tc.op(p); err != tc.want && !errors.Is(err, tc.want) {
							b.Fatalf("got %v, want %v", err, tc.want)
						}
					}
				})
			}
		})
	}
}
