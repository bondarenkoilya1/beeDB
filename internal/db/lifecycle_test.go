package db_test

import (
	"beeDB/catalog"
	"beeDB/cli"
	"beeDB/internal/db"
	"beeDB/storage"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func createDatabase(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	if err := db.CreateDB(path); err != nil {
		t.Fatal(err)
	}
	return path
}

func openDatabase(t *testing.T, path string) *db.Database {
	t.Helper()
	d, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
			t.Error(err)
		}
	})
	return d
}

func snapshot(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestDatabaseLifecycle(t *testing.T) {
	path := createDatabase(t)
	d := openDatabase(t, path)
	if len(d.TableNames) != 0 {
		t.Fatal("expected empty catalog")
	}
	const command = "CREATE TABLE users (id integer, name text);"
	if err := cli.ExecuteSQL(d, command); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, path)
	if err := cli.ExecuteSQL(d, command); err == nil {
		t.Fatal("accepted duplicate in same session")
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := d.File.Stat(); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("file still open: %v", err)
	}
	if err := d.Close(); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("second close: %v", err)
	}
	if err := db.CreateDB(path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("create existing: %v", err)
	}
	reopened := openDatabase(t, path)
	if _, ok := reopened.TableNames["users"]; !ok {
		t.Fatal("missing users after reopen")
	}
	if err := cli.ExecuteSQL(reopened, command); err == nil {
		t.Fatal("accepted duplicate after reopen")
	}
	if !bytes.Equal(before, snapshot(t, path)) {
		t.Fatal("existing database changed")
	}
}

func TestMissingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "file.db")
	if err := db.CreateDB(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("create: %v", err)
	}
	path = filepath.Join(t.TempDir(), "absent.db")
	if d, err := db.Open(path); d != nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("open: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected file: %v", err)
	}
}

func TestOpenBadCatalog(t *testing.T) {
	const schema = "[table:users;cells:{id:0}]"
	for _, tt := range []struct {
		name    string
		records []string
	}{
		{"duplicate", []string{schema, schema}},
		{"broken schema", []string{"[table:users;cells:{id:99}]"}},
		{"truncated schema", []string{schema[:len(schema)-1]}},
		{"garbage between schemas", []string{schema, "bad", "[table:posts;cells:{id:0}]"}},
		{"broken root", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := createDatabase(t)
			d := openDatabase(t, path)
			if tt.records == nil {
				if err := storage.WritePage(d.File, 0, make([]byte, storage.PageSize)); err != nil {
					t.Fatal(err)
				}
			}
			for _, s := range tt.records {
				if err := catalog.AddTable(d.File, []byte(s)); err != nil {
					t.Fatal(err)
				}
			}
			if err := d.Close(); err != nil {
				t.Fatal(err)
			}
			before := snapshot(t, path)
			got, err := db.Open(path)
			if got != nil {
				got.Close()
			}
			if err == nil || got != nil {
				t.Fatal("opened corrupt catalog")
			}
			if !bytes.Equal(before, snapshot(t, path)) {
				t.Fatal("open modified damaged file")
			}
		})
	}
}

func TestReopenMultiPageCatalog(t *testing.T) {
	path := createDatabase(t)
	d := openDatabase(t, path)
	const count = 160
	for i := range count {
		if err := catalog.AddTable(d.File, []byte(fmt.Sprintf("[table:table%d;cells:{id:0}]", i))); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openDatabase(t, path)
	if len(reopened.TableNames) != count {
		t.Fatalf("got %d tables", len(reopened.TableNames))
	}
	for i := range count {
		name := fmt.Sprintf("table%d", i)
		if _, ok := reopened.TableNames[name]; !ok {
			t.Fatalf("lost %s", name)
		}
	}
}
