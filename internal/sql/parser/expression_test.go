package parser_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/lexer"
	"beeDB/internal/sql/parser"
)

// Render the actual AST with every operation parenthesized to expose grouping.
func tree(sql string, e ast.Expr) string {
	switch v := e.(type) {
	case ast.Ident:
		return v.Name
	case *ast.Literal:
		return v.Raw
	case *ast.ParenExpr:
		return tree(sql, v.Inner)
	case *ast.UnaryExpr:
		return fmt.Sprintf("(%s %s)", sql[v.Op.Start:v.Op.End], tree(sql, v.Operand))
	case *ast.BinaryExpr:
		return fmt.Sprintf("(%s %s %s)", tree(sql, v.Left), sql[v.Op.Start:v.Op.End], tree(sql, v.Right))
	default:
		panic(fmt.Sprintf("unexpected expression %T", e))
	}
}

func TestExpressionPrecedence(t *testing.T) {
	for _, tt := range []struct{ expr, want string }{
		{"a OR b AND c", "(a OR (b AND c))"},
		{"(a OR b) AND c", "((a OR b) AND c)"},
		{"NOT age < 18 AND active", "((NOT (age < 18)) AND active)"},
		{"NOT NOT a = b OR c", "((NOT (NOT (a = b))) OR c)"},
		{"a + b * c >= d - 2", "((a + (b * c)) >= (d - 2))"},
		{"10 - 3 - 2", "((10 - 3) - 2)"},
		{"20 / 5 % 3 * 2", "(((20 / 5) % 3) * 2)"},
		{"- +x * -(y + 3)", "((- (+ x)) * (- (y + 3)))"},
		{"a - -2", "(a - (- 2))"},
		{"a AND b AND c OR d OR e", "((((a AND b) AND c) OR d) OR e)"},
		{"(a < b) = true", "((a < b) = true)"},
		{"name = 'Ира' OR age + 1 <> 7", "((name = 'Ира') OR ((age + 1) <> 7))"},
	} {
		t.Run(tt.expr, func(t *testing.T) {
			sql := "SELECT * FROM users WHERE " + tt.expr + " ;"
			stmt, err := parser.Parse(sql)
			if err != nil {
				t.Fatal(err)
			}
			filter := stmt.(*ast.Select).Where
			if got := tree(sql, filter); got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
			span := filter.Bounds()
			if got := sql[span.Start:span.End]; got != tt.expr {
				t.Fatalf("span %q, want %q", got, tt.expr)
			}
		})
	}
}

func TestExpressionStatements(t *testing.T) {
	const sql = "UPDATE users SET age = (age + 1) * 2, active = NOT banned WHERE (id = 7 OR vip);"
	stmt, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	u := stmt.(*ast.Update)
	if len(u.Assignments) != 2 || tree(sql, u.Assignments[0].Value) != "((age + 1) * 2)" || tree(sql, u.Assignments[1].Value) != "(NOT banned)" {
		t.Fatalf("assignments: %+v", u.Assignments)
	}
	group := u.Where.(*ast.ParenExpr)
	inner := group.Inner.Bounds()
	if sql[inner.Start:inner.End] != "id = 7 OR vip" || sql[group.Start:group.End] != "(id = 7 OR vip)" || u.End != len(sql)-1 {
		t.Fatalf("bounds: %+v", u)
	}
	const del = "DELETE FROM t WHERE NOT (a OR b) AND x <= 2"
	stmt, err = parser.Parse(del)
	if err != nil {
		t.Fatal(err)
	}
	if got := tree(del, stmt.(*ast.Delete).Where); got != "((NOT (a OR b)) AND (x <= 2))" {
		t.Fatal(got)
	}
}

func TestExpressionErrors(t *testing.T) {
	for _, tt := range []struct{ expr, bad string }{
		{"()", ")"}, {"(a", ""}, {"a +", ""}, {"a OR AND b", "AND"}, {"1 * )", ")"},
		{"a < b >= c", ">="}, {"NOT", ""}, {"a / -", ""}, {"a = NOT b", "NOT"},
		{"a + (b, c)", ","}, {"a AND NOT ()", ")"}, {"(a))", ")"},
	} {
		sql := "SELECT * FROM t WHERE " + tt.expr
		stmt, err := parser.Parse(sql)
		var syntax *parser.Error
		if stmt != nil || !errors.As(err, &syntax) || syntax.Offset != strings.LastIndex(sql, tt.bad) {
			t.Errorf("%q: got %T, %v", tt.expr, stmt, err)
		}
	}
	_, err := parser.Parse("UPDATE t SET x = (1 + @)")
	var lex *lexer.Error
	if !errors.As(err, &lex) {
		t.Fatalf("lost lexer error: %v", err)
	}
	for _, v := range []string{"1+2", "-(2)", "NOT true"} {
		if _, err := parser.Parse("INSERT INTO t (a) VALUES (" + v + ")"); err == nil {
			t.Fatalf("accepted INSERT expression %s", v)
		}
	}
}

func TestExpressionDepth(t *testing.T) {
	const start = "DELETE FROM t WHERE "
	for _, prefix := range []string{"(", "NOT ", "- "} {
		suffix := ""
		if prefix == "(" {
			suffix = ")"
		}
		for _, n := range []int{256, 257} {
			sql := start + strings.Repeat(prefix, n) + "x" + strings.Repeat(suffix, n)
			_, err := parser.Parse(sql)
			if n == 256 && err != nil {
				t.Fatal(err)
			}
			var syntax *parser.Error
			if n == 257 && (!errors.As(err, &syntax) || syntax.Offset != len(start)+256*len(prefix)) {
				t.Fatalf("nesting: %v", err)
			}
		}
	}
	_, err := parser.Parse(start + strings.Repeat("x + ", 1000) + "1")
	if err != nil {
		t.Fatal(err)
	}
}
