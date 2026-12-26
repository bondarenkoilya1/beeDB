package ast_test

import (
	"fmt"

	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/lexer"
	"beeDB/internal/sql/token"
)

// Build the tree by hand to show what the parser will produce.
func ExampleSelect() {
	const sql = "SELECT name FROM users WHERE age >= 18 AND active;"
	l := lexer.New(sql)
	ident := func(t token.Token) ast.Ident {
		return ast.Ident{Span: ast.Span{Start: t.Start, End: t.End}, Name: sql[t.Start:t.End]}
	}

	start := l.Next() // SELECT
	name := ident(l.Next())
	l.Next() // FROM
	users := ident(l.Next())
	l.Next() // WHERE
	age := ident(l.Next())
	gte := l.Next()
	n := l.Next()
	and := l.Next()
	active := ident(l.Next())

	comparison := &ast.BinaryExpr{
		Span: ast.Span{Start: age.Start, End: n.End},
		Left: age,
		Op:   gte,
		Right: &ast.Literal{
			Span: ast.Span{Start: n.Start, End: n.End},
			Kind: n.Kind,
			Raw:  sql[n.Start:n.End],
		},
	}
	stmt := &ast.Select{
		Span:    ast.Span{Start: start.Start, End: active.End},
		Table:   users,
		Columns: []ast.Ident{name},
		Where: &ast.BinaryExpr{
			Span:  ast.Span{Start: age.Start, End: active.End},
			Left:  comparison,
			Op:    and,
			Right: active,
		},
	}

	filter := stmt.Where.(*ast.BinaryExpr)
	left := filter.Left.Bounds()
	right := filter.Right.Bounds()
	fmt.Println(stmt.Table.Name, stmt.Columns[0].Name)
	fmt.Println(sql[left.Start:left.End])
	fmt.Println(sql[filter.Op.Start:filter.Op.End], sql[right.Start:right.End])
	// Output:
	// users name
	// age >= 18
	// AND active
}

func ExampleLiteral() {
	const sql = "VALUES ('Ира, O''Neil')"
	l := lexer.New(sql)
	l.Next() // VALUES
	l.Next() // (
	t := l.Next()
	value := &ast.Literal{
		Span: ast.Span{Start: t.Start, End: t.End},
		Kind: t.Kind,
		Raw:  sql[t.Start:t.End],
	}
	fmt.Println(value.Kind == token.StringLiteral, value.Raw)
	// Output:
	// true 'Ира, O''Neil'
}
