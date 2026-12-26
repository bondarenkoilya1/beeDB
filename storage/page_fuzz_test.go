package storage

import (
	"bytes"
	"errors"
	"testing"
)

// Each triple selects an operation, a slot and a record size. Keep the
// directory in the model even when a deleted record releases its payload.
func FuzzPageOperations(f *testing.F) {
	const (
		insert = iota
		update
		remove
		compact
		reload
	)
	f.Add([]byte{insert, 0, 8, insert, 0, 4, update, 0, 3, remove, 1, 0, compact, 0, 0, reload, 0, 0})
	f.Add([]byte{insert, 0, 253, update, 0, 2, insert, 0, 252, update, 1, 253, reload, 0, 0})
	f.Add([]byte{insert, 0, 253, remove, 0, 0, insert, 0, 252, compact, 0, 0})
	f.Add([]byte{insert, 0, 0, update, 0, 1, insert, 0, 1, remove, 0, 0, update, 0, 5, remove, 0, 0})

	f.Fuzz(func(t *testing.T, program []byte) {
		p := NewSlottedPage(PageData)
		var model [][]byte
		// Bound the cost of checking every slot after each operation.
		for step := 0; step < 64 && len(program) >= 3; step++ {
			op, id, size := program[0]%5, SlotID(program[1]), int(program[2])
			program = program[3:]
			// Exercise exact fits and one-byte overflows on a nearly full page.
			if size >= 252 {
				size = PayloadSize - SlotSize + size - 253
			}
			free := PayloadSize - len(model)*SlotSize
			for _, r := range model {
				free -= len(r)
			}
			before := bytes.Clone(p.Bytes())
			var got, want error
			switch op {
			case insert:
				data := bytes.Repeat([]byte{byte(step + 1)}, size)
				var assigned SlotID
				assigned, got = p.Insert(data)
				switch {
				case size == 0:
					want = ErrEmptyRecord
				case size+SlotSize > free:
					want = ErrPageFull
				default:
					if int(assigned) != len(model) {
						t.Fatalf("step %d: insert returned slot %d, want %d", step, assigned, len(model))
					}
					model = append(model, data)
				}
			case update, remove:
				switch {
				case op == update && size == 0:
					want = ErrEmptyRecord
				case int(id) >= len(model):
					want = ErrInvalidSlot
				case model[id] == nil:
					want = ErrRecordDeleted
				case op == update && size > free+len(model[id]):
					want = ErrPageFull
				}
				if op == remove {
					got = p.Delete(id)
					if want == nil {
						model[id] = nil
					}
				} else {
					data := bytes.Repeat([]byte{byte(step + 1)}, size)
					got = p.Update(id, data)
					if want == nil {
						model[id] = data
					}
				}
			case compact:
				got = p.Compact()
				if p.FreeSpace() != free {
					t.Fatalf("step %d: compact left %d bytes, want %d", step, p.FreeSpace(), free)
				}
			case reload:
				p, got = LoadSlottedPage(p.Bytes())
			}
			if !errors.Is(got, want) {
				t.Fatalf("step %d op %d slot %d size %d: got %v, want %v", step, op, id, size, got, want)
			}
			if got != nil && !bytes.Equal(before, p.Bytes()) {
				t.Fatalf("step %d: failed operation modified page", step)
			}
			checkPageModel(t, p, model, step)
		}
	})
}

func checkPageModel(t *testing.T, p *SlottedPage, model [][]byte, step int) {
	t.Helper()
	h := p.Header()
	if err := h.Validate(); err != nil {
		t.Fatalf("step %d: %v", step, err)
	}
	if int(h.SlotCount) != len(model) || h.Type != PageData || h.NextPage != InvalidPageNumber {
		t.Fatalf("step %d: unexpected header %+v", step, h)
	}
	for i, want := range model {
		got, err := p.Read(SlotID(i))
		if want == nil && errors.Is(err, ErrRecordDeleted) {
			continue
		}
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("step %d slot %d: got %d bytes (%v), want %d", step, i, len(got), err, len(want))
		}
	}
}

// Mutate the header and directory independently of the payload. Loading
// validates only the header, so invalid slot ranges can reach Compact.
func FuzzCompactLayout(f *testing.F) {
	p := NewSlottedPage(PageData)
	for _, s := range []string{"first", "second", "third"} {
		if _, err := p.Insert([]byte(s)); err != nil {
			f.Fatal(err)
		}
	}
	prefix := p.Bytes()[:p.Header().FreeStart]
	f.Add(bytes.Clone(prefix))
	copy(prefix[slotOffset(1):slotOffset(2)], prefix[slotOffset(0):slotOffset(1)])
	f.Add(prefix)
	f.Fuzz(func(t *testing.T, data []byte) {
		var raw [PageSize]byte
		copy(raw[:], data)
		page, err := LoadSlottedPage(raw[:])
		if err != nil {
			return
		}
		err = page.Compact()
		if err != nil {
			if !errors.Is(err, ErrCorruptSlot) || !bytes.Equal(page.Bytes(), raw[:]) {
				t.Fatalf("invalid rejection: %v", err)
			}
			return
		}
		packed := bytes.Clone(page.Bytes())
		if err := page.Compact(); err != nil || !bytes.Equal(page.Bytes(), packed) {
			t.Fatalf("unstable compaction: %v", err)
		}
	})
}
