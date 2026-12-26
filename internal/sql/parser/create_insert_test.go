package parser_test

import (
	"errors"
	"strings"
	"testing"

	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/lexer"
	"beeDB/internal/sql/parser"
	"beeDB/internal/sql/token"
)

func TestCreateTable(t *testing.T) {
	for _, keyword := range []string{"TABLE", "table"} {
		body := "CrEaTe " + keyword + " Users (name text, age INTEGER, active bool)"
		sql := " /*ok*/ " + body + " ;"
		stmt, err := parser.Parse(sql)
		if err != nil {
			t.Fatal(err)
		}
		create, ok := stmt.(*ast.CreateTable)
		if !ok || create.Table.Name != "Users" || sql[create.Start:create.End] != body {
			t.Fatalf("unexpected statement %+v", stmt)
		}
		want := [][2]string{{"name", "text"}, {"age", "INTEGER"}, {"active", "bool"}}
		if len(create.Columns) != len(want) {
			t.Fatalf("columns: %+v", create.Columns)
		}
		for i, col := range create.Columns {
			if col.Name.Name != want[i][0] || col.TypeName.Name != want[i][1] || sql[col.TypeName.Start:col.TypeName.End] != want[i][1] {
				t.Fatalf("column %d: %+v", i, col)
			}
		}
	}
}

func TestInsertValues(t *testing.T) {
	const body = "insert into Users (name,age,a,b,c,d) VALUES ('Ира, O''Neil)',001,TRUE,false,NULL,'')"
	sql := "-- ввод\n" + body + "; -- end"
	stmt, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	row, ok := stmt.(*ast.Insert)
	if !ok || row.Table.Name != "Users" || sql[row.Start:row.End] != body {
		t.Fatalf("unexpected statement %+v", stmt)
	}
	want := []struct {
		name string
		kind token.Kind
		raw  string
	}{
		{"name", token.StringLiteral, "'Ира, O''Neil)'"},
		{"age", token.IntegerLiteral, "001"},
		{"a", token.True, "TRUE"},
		{"b", token.False, "false"},
		{"c", token.Null, "NULL"},
		{"d", token.StringLiteral, "''"},
	}
	if len(row.Columns) != len(want) || len(row.Values) != len(want) {
		t.Fatalf("unexpected row %+v", row)
	}
	for i, w := range want {
		v, ok := row.Values[i].(*ast.Literal)
		if !ok || row.Columns[i].Name != w.name || v.Kind != w.kind || v.Raw != w.raw || sql[v.Start:v.End] != w.raw {
			t.Fatalf("column %d: %+v, %+v", i, row.Columns[i], row.Values[i])
		}
	}
}

func TestInsertSignedAndLegacyValues(t *testing.T) {
	const sql = "INSERT INTO t (a,b,c) VALUES (Alex,- /* gap */ 42,+7)"
	stmt, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	values := stmt.(*ast.Insert).Values
	if len(values) != 3 {
		t.Fatalf("got %d values", len(values))
	}
	if name, ok := values[0].(ast.Ident); !ok || name.Name != "Alex" {
		t.Fatalf("legacy name: %+v", values[0])
	}
	for i, tt := range []struct {
		op        token.Kind
		raw, text string
	}{
		{token.Minus, "42", "- /* gap */ 42"}, {token.Plus, "7", "+7"},
	} {
		u, ok := values[i+1].(*ast.UnaryExpr)
		if !ok || u.Op.Kind != tt.op || sql[u.Start:u.End] != tt.text {
			t.Fatalf("unexpected sign: %+v", values[i+1])
		}
		n, ok := u.Operand.(*ast.Literal)
		if !ok || n.Kind != token.IntegerLiteral || n.Raw != tt.raw {
			t.Fatalf("unexpected operand: %+v", u.Operand)
		}
	}
}

func TestCreateInsertSyntax(t *testing.T) {
	for _, tt := range []struct{ sql, bad string }{
		{"CREATE users (id integer)", "users"},
		{"CREATE TABLE (id integer)", "("},
		{"CREATE TABLE t id integer", "id"},
		{"CREATE TABLE t ()", ")"},
		{"CREATE TABLE t (id)", ")"},
		{"CREATE TABLE t (id integer,) ", ") "},
		{"CREATE TABLE t (id integer name text)", "name"},
		{"INSERT t (a) VALUES (1)", "t ("},
		{"INSERT INTO (a) VALUES (1)", "(a)"},
		{"INSERT INTO t VALUES (1)", "VALUES"},
		{"INSERT INTO t () VALUES (1)", ") VALUES"},
		{"INSERT INTO t (a,) VALUES (1)", ") VALUES"},
		{"INSERT INTO t (a VALUES (1)", "VALUES"},
		{"INSERT INTO t (a) (1)", "(1)"},
		{"INSERT INTO t (a) VALUES 1", "1"},
		{"INSERT INTO t (a) VALUES ()", ")"},
		{"INSERT INTO t (a) VALUES (1,)", ")"},
		{"INSERT INTO t (a) VALUES (-true)", "true"},
		{"INSERT INTO t (a) VALUES (1+2)", "+2"},
		{"INSERT INTO t (a) VALUES (1;", ";"},
		{"INSERT INTO t (a) VALUES (1), (2)", ", ("},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			var syntax *parser.Error
			if stmt != nil || !errors.As(err, &syntax) {
				t.Fatalf("got %T, %v", stmt, err)
			}
			if want := strings.LastIndex(tt.sql, tt.bad); syntax.Offset != want {
				t.Fatalf("at %d, want %d: %v", syntax.Offset, want, syntax)
			}
		})
	}
}

func TestInsertUnclosedString(t *testing.T) {
	_, err := parser.Parse("INSERT INTO t (a) VALUES ('oops)")
	var lex *lexer.Error
	if !errors.As(err, &lex) || lex.Message != "unterminated string literal" {
		t.Fatalf("got %v", err)
	}
}
