package parser_test

import (
	"errors"
	"fmt"
	"testing"

	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/lexer"
	"beeDB/internal/sql/parser"
)

func ExampleParse() {
	stmt, err := parser.Parse("DROP TABLE users;")
	if err != nil {
		fmt.Println(err)
		return
	}
	drop := stmt.(*ast.DropTable)
	fmt.Println(drop.Table.Name)
	// Output: users
}

func TestDropTable(t *testing.T) {
	for _, tt := range []struct {
		sql, statement, name string
	}{
		{"DROP TABLE users;", "DROP TABLE users", "users"},
		{"drop table _T2", "drop table _T2", "_T2"},
		{"-- Ира\r\n DrOp/*ok*/TaBlE Users1 ; -- end", "DrOp/*ok*/TaBlE Users1", "Users1"},
		{" DROP TABLE x /* end */", "DROP TABLE x", "x"},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			if err != nil {
				t.Fatal(err)
			}
			drop, ok := stmt.(*ast.DropTable)
			if !ok {
				t.Fatalf("expected DropTable, got %T", stmt)
			}
			s := stmt.Bounds()
			if got := tt.sql[s.Start:s.End]; got != tt.statement {
				t.Fatalf("statement %q, want %q", got, tt.statement)
			}
			name := drop.Table
			if name.Name != tt.name || tt.sql[name.Start:name.End] != tt.name {
				t.Fatalf("unexpected identifier %+v", name)
			}
		})
	}
}

func TestSyntaxError(t *testing.T) {
	for _, tt := range []struct {
		sql     string
		offset  int
		message string
	}{
		{"", 0, "expected CREATE, DROP, INSERT, SELECT, UPDATE or DELETE, got end of input"},
		{"-- hello", 8, "expected CREATE, DROP, INSERT, SELECT, UPDATE or DELETE, got end of input"},
		{"CREATE VIEW x (id integer)", 7, "expected TABLE, got \"VIEW\""},
		{"DROP VIEW x", 5, "expected TABLE, got \"VIEW\""},
		{"DROP users", 5, "expected TABLE, got \"users\""},
		{"DROP TABLE", 10, "expected identifier, got end of input"},
		{"DROP TABLE ;", 11, "expected identifier, got \";\""},
		{"DROP TABLE SELECT", 11, "expected identifier, got \"SELECT\""},
		{"DROP TABLE users extra;", 17, "expected end of input, got \"extra\""},
		{"DROP TABLE users;;", 17, "expected end of input, got \";\""},
		{"DROP TABLE a; DROP TABLE b;", 14, "expected end of input, got \"DROP\""},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			var syntax *parser.Error
			if stmt != nil || !errors.As(err, &syntax) {
				t.Fatalf("got %T, %v", stmt, err)
			}
			if syntax.Offset != tt.offset || syntax.Message != tt.message {
				t.Fatalf("unexpected error at %d: %v", syntax.Offset, syntax)
			}
		})
	}
}

func TestSyntaxPosition(t *testing.T) {
	_, err := parser.Parse("DROP TABLE\r\n/*Ира*/ ;")
	const want = "SQL parser at 2:9: expected identifier, got \";\"\n/*Ира*/ ;\n        ^"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %s", err, want)
	}
}

func TestLexicalError(t *testing.T) {
	for _, sql := range []string{"@", "DROP !", "DROP TABLE 'abc", "DROP TABLE t @", "DROP TABLE t; /*"} {
		stmt, err := parser.Parse(sql)
		var lex *lexer.Error
		if stmt != nil || !errors.As(err, &lex) {
			t.Errorf("%q: got %T, %v", sql, stmt, err)
		}
	}
}
