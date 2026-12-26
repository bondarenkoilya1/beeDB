package parser

import (
	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/token"
)

// parseList parses Item { "," Item }. The caller owns the delimiters.
// Requiring an item on every iteration rejects empty lists and trailing commas.
func parseList[T any](p *parser, parseItem func() (T, error)) ([]T, error) {
	var items []T
	for {
		item, err := parseItem()
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		if !p.match(token.Comma) {
			return items, nil
		}
	}
}

// CreateTable = "CREATE" "TABLE" Ident "(" ColumnDef { "," ColumnDef } ")" .
func (p *parser) parseCreateTable() (ast.Statement, error) {
	start := p.current.Start
	p.advance() // CREATE
	table, err := p.parseTableName()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.LParen, "'('"); err != nil {
		return nil, err
	}
	columns, err := parseList(p, p.parseColumnDef)
	if err != nil {
		return nil, err
	}
	end, err := p.expect(token.RParen, "')'")
	if err != nil {
		return nil, err
	}
	return &ast.CreateTable{
		Span:    ast.Span{Start: start, End: end.End},
		Table:   table,
		Columns: columns,
	}, nil
}

func (p *parser) parseColumnDef() (ast.ColumnDef, error) {
	name, err := p.parseIdent()
	if err != nil {
		return ast.ColumnDef{}, err
	}
	typ, err := p.parseIdent()
	if err != nil {
		return ast.ColumnDef{}, err
	}
	return ast.ColumnDef{Name: name, TypeName: typ}, nil
}

// Insert = "INSERT" "INTO" Ident "(" Names ")" "VALUES" "(" Value { "," Value } ")" .
func (p *parser) parseInsert() (ast.Statement, error) {
	start := p.current.Start
	p.advance() // INSERT
	if _, err := p.expect(token.Into, "INTO"); err != nil {
		return nil, err
	}
	table, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.LParen, "'('"); err != nil {
		return nil, err
	}
	columns, err := parseList(p, p.parseIdent)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.RParen, "')'"); err != nil {
		return nil, err
	}
	if _, err := p.expect(token.Values, "VALUES"); err != nil {
		return nil, err
	}
	if _, err := p.expect(token.LParen, "'('"); err != nil {
		return nil, err
	}
	values, err := parseList(p, p.parseValue)
	if err != nil {
		return nil, err
	}
	end, err := p.expect(token.RParen, "')'")
	if err != nil {
		return nil, err
	}
	return &ast.Insert{
		Span:    ast.Span{Start: start, End: end.End},
		Table:   table,
		Columns: columns,
		Values:  values,
	}, nil
}

func (p *parser) parseValue() (ast.Expr, error) {
	if !p.check(token.Plus) && !p.check(token.Minus) {
		return p.parseAtom()
	}
	op := p.current
	p.advance()
	if !p.check(token.IntegerLiteral) {
		return nil, p.expected("integer after sign")
	}
	number := p.parseLiteral()
	return &ast.UnaryExpr{
		Span: ast.Span{Start: op.Start, End: number.End},
		Op:   op, Operand: number,
	}, nil
}

// parseLiteral consumes a token already classified as a literal by the caller.
func (p *parser) parseLiteral() *ast.Literal {
	t := p.current
	p.advance()
	return &ast.Literal{
		Span: ast.Span{Start: t.Start, End: t.End},
		Kind: t.Kind,
		Raw:  p.source[t.Start:t.End],
	}
}

func (p *parser) parseAtom() (ast.Expr, error) {
	switch p.current.Kind {
	case token.Ident:
		return p.parseIdent()
	case token.IntegerLiteral, token.StringLiteral, token.True, token.False, token.Null:
		return p.parseLiteral(), nil
	default:
		return nil, p.expected("value")
	}
}
