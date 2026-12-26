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

func TestSelectColumns(t *testing.T) {
	const body = "SeLeCt name, age FROM Users WHERE age >= 18"
	sql := "/*Ира*/ " + body + " ; -- end"
	stmt, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	s, ok := stmt.(*ast.Select)
	if !ok || s.Star || s.Table.Name != "Users" || sql[s.Start:s.End] != body {
		t.Fatalf("unexpected SELECT: %+v", stmt)
	}
	if len(s.Columns) != 2 || s.Columns[0].Name != "name" || s.Columns[1].Name != "age" {
		t.Fatalf("columns: %+v", s.Columns)
	}
	cmp, ok := s.Where.(*ast.BinaryExpr)
	if !ok || cmp.Op.Kind != token.GTE || sql[cmp.Start:cmp.End] != "age >= 18" {
		t.Fatalf("filter: %+v", s.Where)
	}
	left, ok := cmp.Left.(ast.Ident)
	if !ok || left.Name != "age" {
		t.Fatalf("left operand: %+v", cmp.Left)
	}
	right, ok := cmp.Right.(*ast.Literal)
	if !ok || right.Kind != token.IntegerLiteral || right.Raw != "18" {
		t.Fatalf("right operand: %+v", cmp.Right)
	}
}

func TestUpdateAssignments(t *testing.T) {
	const sql = "UPDATE users SET name='Ира, O''Neil', active=false, adult=age>=18 WHERE id=-2;"
	stmt, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	u, ok := stmt.(*ast.Update)
	if !ok || u.Table.Name != "users" || len(u.Assignments) != 3 || sql[u.Start:u.End] != strings.TrimSuffix(sql, ";") {
		t.Fatalf("update: %+v", stmt)
	}
	for i, tt := range []struct{ name, value string }{
		{"name", "'Ира, O''Neil'"}, {"active", "false"}, {"adult", "age>=18"},
	} {
		a := u.Assignments[i]
		span := a.Value.Bounds()
		if a.Column.Name != tt.name || sql[span.Start:span.End] != tt.value {
			t.Fatalf("assignment %d: %+v", i, a)
		}
	}
	filter, ok := u.Where.(*ast.BinaryExpr)
	if !ok || filter.Op.Kind != token.Eq || sql[filter.Start:filter.End] != "id=-2" {
		t.Fatalf("where: %+v", u.Where)
	}
}

func TestDeleteComparisons(t *testing.T) {
	for op, kind := range map[string]token.Kind{"=": token.Eq, "<>": token.NotEq, "!=": token.NotEq, "<": token.LT, "<=": token.LTE, ">": token.GT, ">=": token.GTE} {
		sql := "delete from users where a" + op + "b"
		stmt, err := parser.Parse(sql)
		if err != nil {
			t.Fatal(err)
		}
		d := stmt.(*ast.Delete)
		cmp, ok := d.Where.(*ast.BinaryExpr)
		if !ok || cmp.Op.Kind != kind || sql[cmp.Op.Start:cmp.Op.End] != op || d.Table.Name != "users" || d.End != len(sql) {
			t.Fatalf("%s: %+v", sql, d)
		}
	}
}

func TestOptionalWhere(t *testing.T) {
	for _, body := range []string{"SELECT * FROM t", "UPDATE t SET x = NULL", "DELETE FROM t"} {
		stmt, err := parser.Parse(body + " /* end */;")
		if err != nil {
			t.Fatal(err)
		}
		if stmt.Bounds() != (ast.Span{Start: 0, End: len(body)}) {
			t.Fatalf("%s: %+v", body, stmt.Bounds())
		}
		var where ast.Expr
		switch s := stmt.(type) {
		case *ast.Select:
			if !s.Star || len(s.Columns) != 0 {
				t.Fatal("expected star projection")
			}
			where = s.Where
		case *ast.Update:
			where = s.Where
		case *ast.Delete:
			where = s.Where
		default:
			t.Fatalf("unexpected %T", stmt)
		}
		if where != nil {
			t.Fatalf("unexpected filter: %+v", where)
		}
	}
	stmt, err := parser.Parse("SELECT * FROM t WHERE active")
	if err != nil {
		t.Fatal(err)
	}
	if name, ok := stmt.(*ast.Select).Where.(ast.Ident); !ok || name.Name != "active" {
		t.Fatalf("filter: %+v", stmt)
	}
}

func TestStatementErrors(t *testing.T) {
	for _, tt := range []struct{ sql, bad string }{
		{"SELECT FROM t", "FROM"},
		{"SELECT a, FROM t", "FROM"},
		{"SELECT *, name FROM t", ","},
		{"SELECT * users", "users"},
		{"SELECT * FROM", ""},
		{"SELECT * FROM t WHERE", ""},
		{"SELECT * FROM t WHERE a < b < c", "<"},
		{"UPDATE SET x=1", "SET"},
		{"UPDATE t x=1", "x"},
		{"UPDATE t SET", ""},
		{"UPDATE t SET a<>1", "<>"},
		{"UPDATE t SET a=,b=1", ","},
		{"UPDATE t SET a=1, WHERE id=2", "WHERE"},
		{"UPDATE t SET a=1 WHERE id=", ""},
		{"DELETE users", "users"},
		{"DELETE FROM ;", ";"},
		{"DELETE FROM t WHERE ;", ";"},
		{"DELETE FROM t; SELECT * FROM t", "SELECT"},
	} {
		t.Run(tt.sql, func(t *testing.T) {
			stmt, err := parser.Parse(tt.sql)
			var syntax *parser.Error
			if stmt != nil || !errors.As(err, &syntax) {
				t.Fatalf("got %T, %v", stmt, err)
			}
			if want := strings.LastIndex(tt.sql, tt.bad); syntax.Offset != want {
				t.Fatalf("got byte %d, want %d: %v", syntax.Offset, want, syntax)
			}
		})
	}
}

func TestStatementLexicalError(t *testing.T) {
	for _, sql := range []string{"SELECT @ FROM t", "UPDATE t SET name='oops", "DELETE FROM t WHERE x /*"} {
		stmt, err := parser.Parse(sql)
		var lex *lexer.Error
		if stmt != nil || !errors.As(err, &lex) {
			t.Fatalf("%q: got %T, %v", sql, stmt, err)
		}
	}
}
