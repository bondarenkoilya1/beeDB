package cli

import (
	"beeDB/internal/db"
	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/parser"
	"beeDB/storage"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func testDB(t *testing.T) *db.Database {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	if err := db.CreateDB(path); err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
	})
	return d
}

func TestSQLBinding(t *testing.T) {
	d := testDB(t)
	if err := ExecuteSQL(d, " -- new table\n cReAtE /* gap */ TaBlE Users (Name TEXT, AgE integer, active BOOL)"); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.TableNames["users"]; !ok {
		t.Fatal("missing users")
	}
	for _, tt := range []struct {
		sql  string
		want []string
	}{
		{"insert into USERS (AGE,NAME,active) values (- /*gap*/ 7,'Ира, O''Neil)',TRUE);", []string{"Ира, O'Neil)", "-7", "true"}},
		{"INSERT INTO users (name,age) VALUES (Alex,+21);", []string{"Alex", "+21", ""}},
		{"INSERT INTO users (name, age) VALUES ('', NULL)", []string{"", "NULL", ""}},
		{"INSERT INTO users (name) VALUES ('a; -- b /*c*/')", []string{"a; -- b /*c*/", "", ""}},
	} {
		stmt, err := parser.Parse(tt.sql)
		if err != nil {
			t.Fatal(err)
		}
		fields, err := bindInsert(d.File, stmt.(*ast.Insert))
		if err != nil || !slices.Equal(fields, tt.want) {
			t.Fatalf("%s: got %q, %v, want %q", tt.sql, fields, err, tt.want)
		}
	}
}

func TestSQLRejectBeforeWrite(t *testing.T) {
	d := testDB(t)
	if err := ExecuteSQL(d, "CREATE TABLE users (id integer, name text, active bool)"); err != nil {
		t.Fatal(err)
	}
	snapshot := func() []byte {
		data, err := os.ReadFile(d.File.Name())
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	before := snapshot()
	for _, tt := range []struct{ sql, reason string }{
		{"create table USERS (a text)", "already exists"},
		{"create table bad (a integer, A text)", "duplicate column"},
		{"create table bad (a uuid)", "invalid data type"},
		{"create table bad (x text); DROP TABLE users", "end of input"},
		{"insert into users (id,name) values (1)", "count mismatch"},
		{"insert into users (id,ID) values (1,2)", "duplicate column"},
		{"insert into users (missing) values (1)", "column not found"},
		{"insert into absent (id) values (1)", "table not found"},
		{"insert into users (id) values ('oops')", "expected integer"},
		{"insert into users (active) values (42)", "expected bool"},
		{"insert into users (name) values (false)", "expected text"},
		{"insert into users (name) values ('oops)", "unterminated string"},
		{"DROP TABLE users", "not implemented"},
		{"SELECT * FROM users", "not implemented"},
		{"UPDATE users SET id=2", "not implemented"},
		{"DELETE FROM users", "not implemented"},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			err := ExecuteSQL(d, tt.sql)
			if err == nil || !strings.Contains(err.Error(), tt.reason) {
				t.Fatalf("expected %q, got %v", tt.reason, err)
			}
			if !bytes.Equal(before, snapshot()) || len(d.TableNames) != 1 {
				t.Fatal("rejected SQL changed database")
			}
		})
	}
	if err := ExecuteSQL(d, "CREATE TABLE big ("+strings.Repeat("x", storage.PageSize)+" text)"); !errors.Is(err, storage.ErrPageFull) {
		t.Fatal(err)
	}
	if !bytes.Equal(before, snapshot()) {
		t.Fatal("oversized schema allocated a page")
	}
}
