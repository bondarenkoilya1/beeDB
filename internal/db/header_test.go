package db

import (
	shared "beeDB"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	if err := CreateDB(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name    string
		version byte
		valid   bool
	}{
		{"current", 1, true},
		{"legacy", 0, true},
		{"unknown", 2, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data[20] = tt.version
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			d, err := Open(path)
			if d != nil {
				defer d.Close()
			}
			if tt.valid && err != nil {
				t.Fatal(err)
			}
			if !tt.valid && !errors.Is(err, shared.ErrInvalidFile) {
				t.Fatalf("want invalid file, got %v", err)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(data, after) {
				t.Fatal("Open modified database")
			}
		})
	}
}
