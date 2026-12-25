package bitmap

import "testing"

func TestNew(t *testing.T) {
	tests := []struct {
		bits int
		want int
	}{
		{0, 0},
		{1, 1},
		{7, 1},
		{8, 1},
		{9, 2},
		{15, 2},
		{16, 2},
		{17, 3},
		{64, 8},
		{65, 9},
		{4096, 512},
	}

	for _, tt := range tests {
		r := New(tt.bits)

		if len(r) != tt.want {
			t.Errorf(
				"New(%d): got %d bytes, want %d",
				tt.bits, len(r), tt.want,
			)
		}
	}
}

func TestInitialState(t *testing.T) {
	r := New(128)

	for i := range 128 {
		if IsSet(r, i) {
			t.Errorf("bit %d is initially set", i)
		}
	}
}

func TestSet(t *testing.T) {
	const bits = 64

	for i := range bits {
		r := New(bits)

		Set(r, i)

		for j := range bits {
			want := i == j

			if got := IsSet(r, j); got != want {
				t.Errorf(
					"Set(%d): bit %d = %t, want %t",
					i, j, got, want,
				)
			}
		}
	}
}

func TestClear(t *testing.T) {
	const bits = 64

	for i := range bits {
		r := New(bits)

		for j := range r {
			r[j] = 0xFF
		}

		Clear(r, i)

		for j := range bits {
			want := i != j

			if got := IsSet(r, j); got != want {
				t.Errorf(
					"Clear(%d): bit %d = %t, want %t",
					i, j, got, want,
				)
			}
		}
	}
}

func TestToggle(t *testing.T) {
	const bits = 64

	for i := range bits {
		r := New(bits)

		Toggle(r, i)

		for j := range bits {
			want := i == j

			if got := IsSet(r, j); got != want {
				t.Errorf(
					"Toggle(%d): bit %d = %t, want %t",
					i, j, got, want,
				)
			}
		}

		Toggle(r, i)

		for j, b := range r {
			if b != 0 {
				t.Errorf(
					"Toggle(%d) twice: byte %d = %08b",
					i, j, b,
				)
			}
		}
	}
}

func TestIdempotency(t *testing.T) {
	r := New(64)

	for i := range 64 {
		Set(r, i)
		Set(r, i)

		if !IsSet(r, i) {
			t.Errorf("Set is not idempotent at bit %d", i)
		}

		Clear(r, i)
		Clear(r, i)

		if IsSet(r, i) {
			t.Errorf("Clear is not idempotent at bit %d", i)
		}
	}
}

func TestBinaryRepresentation(t *testing.T) {
	r := New(16)

	for _, idx := range []int{0, 3, 7, 8, 15} {
		Set(r, idx)
	}

	want := []byte{0x89, 0x81}

	for i, b := range want {
		if r[i] != b {
			t.Errorf(
				"byte %d: got %08b, want %08b",
				i, r[i], b,
			)
		}
	}
}

func TestIsSet(t *testing.T) {
	r := Record{0b10101010, 0b01010101}

	for i := range 16 {
		want := i%2 == 1

		if i >= 8 {
			want = !want
		}

		if got := IsSet(r, i); got != want {
			t.Errorf(
				"IsSet(%d): got %t, want %t",
				i, got, want,
			)
		}
	}
}

func TestSetAll(t *testing.T) {
	r := New(64)

	for i := range 64 {
		Set(r, i)
	}

	for i, b := range r {
		if b != 0xFF {
			t.Errorf(
				"byte %d: got %08b, want 11111111",
				i, b,
			)
		}
	}
}

func TestClearAll(t *testing.T) {
	r := New(64)

	for i := range r {
		r[i] = 0xFF
	}

	for i := range 64 {
		Clear(r, i)
	}

	for i, b := range r {
		if b != 0 {
			t.Errorf(
				"byte %d: got %08b, want 00000000",
				i, b,
			)
		}
	}
}

func FuzzBitmap(f *testing.F) {
	f.Add([]byte{0, 7, 8, 15, 63, 255})
	f.Add([]byte{0, 0, 0, 1, 1, 1})
	f.Add([]byte{7, 71, 135, 199})

	f.Fuzz(func(t *testing.T, operations []byte) {
		const bits = 64

		r := New(bits)
		model := make([]bool, bits)

		for _, op := range operations {
			idx := int(op) % bits

			switch int(op) / bits {
			case 0:
				Set(r, idx)
				model[idx] = true

			case 1:
				Clear(r, idx)
				model[idx] = false

			case 2:
				Toggle(r, idx)
				model[idx] = !model[idx]

			case 3:
				// Read-only operation.
			}

			for i, want := range model {
				if got := IsSet(r, i); got != want {
					t.Fatalf(
						"op=%d, bit=%d: got %t, want %t",
						op, i, got, want,
					)
				}
			}
		}
	})
}

var benchmarkResult bool

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		r := New(4096)
		benchmarkResult = len(r) != 0
	}
}

func BenchmarkSet(b *testing.B) {
	r := New(4096)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		Set(r, i%4096)
	}
}

func BenchmarkClear(b *testing.B) {
	r := New(4096)

	for i := range r {
		r[i] = 0xFF
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		Clear(r, i%4096)
	}
}

func BenchmarkToggle(b *testing.B) {
	r := New(4096)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		Toggle(r, i%4096)
	}
}

func BenchmarkIsSet(b *testing.B) {
	r := New(4096)

	for i := 0; i < 4096; i += 2 {
		Set(r, i)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		benchmarkResult = IsSet(r, i%4096)
	}
}
