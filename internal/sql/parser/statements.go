package parser

import (
	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/token"
)

// Select = "SELECT" ( "*" | Names ) "FROM" Ident [ Where ] .
func (p *parser) parseSelect() (ast.Statement, error) {
	start := p.current.Start
	p.advance() // SELECT
	star := p.match(token.Asterisk)
	var columns []ast.Ident
	if !star {
		names, err := parseList(p, p.parseIdent)
		if err != nil {
			return nil, err
		}
		columns = names
	}
	table, err := p.parseFrom()
	if err != nil {
		return nil, err
	}
	where, end, err := p.parseWhere(table.End)
	if err != nil {
		return nil, err
	}
	return &ast.Select{
		Span:    ast.Span{Start: start, End: end},
		Table:   table,
		Star:    star,
		Columns: columns,
		Where:   where,
	}, nil
}

func (p *parser) parseFrom() (ast.Ident, error) {
	if _, err := p.expect(token.From, "FROM"); err != nil {
		return ast.Ident{}, err
	}
	return p.parseIdent()
}

// Update = "UPDATE" Ident "SET" Assignment { "," Assignment } [ Where ] .
func (p *parser) parseUpdate() (ast.Statement, error) {
	start := p.current.Start
	p.advance() // UPDATE
	table, err := p.parseIdent()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(token.Set, "SET"); err != nil {
		return nil, err
	}
	assignments, err := parseList(p, p.parseAssignment)
	if err != nil {
		return nil, err
	}
	last := assignments[len(assignments)-1]
	where, end, err := p.parseWhere(last.Value.Bounds().End)
	if err != nil {
		return nil, err
	}
	return &ast.Update{
		Span:        ast.Span{Start: start, End: end},
		Table:       table,
		Assignments: assignments,
		Where:       where,
	}, nil
}

func (p *parser) parseAssignment() (ast.Assignment, error) {
	column, err := p.parseIdent()
	if err != nil {
		return ast.Assignment{}, err
	}
	if _, err := p.expect(token.Eq, "'='"); err != nil {
		return ast.Assignment{}, err
	}
	value, err := p.parseExpr()
	if err != nil {
		return ast.Assignment{}, err
	}
	return ast.Assignment{Column: column, Value: value}, nil
}

// Delete = "DELETE" "FROM" Ident [ Where ] .
func (p *parser) parseDelete() (ast.Statement, error) {
	start := p.current.Start
	p.advance() // DELETE
	table, err := p.parseFrom()
	if err != nil {
		return nil, err
	}
	where, end, err := p.parseWhere(table.End)
	if err != nil {
		return nil, err
	}
	return &ast.Delete{
		Span:  ast.Span{Start: start, End: end},
		Table: table,
		Where: where,
	}, nil
}

// Without WHERE the statement ends at the preceding table or assignment.
func (p *parser) parseWhere(end int) (ast.Expr, int, error) {
	if !p.match(token.Where) {
		return nil, end, nil
	}
	expr, err := p.parseExpr()
	if err != nil {
		return nil, 0, err
	}
	return expr, expr.Bounds().End, nil
}

// Initially support one comparison between values in WHERE and SET.
func (p *parser) parseExpr() (ast.Expr, error) {
	left, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	switch p.current.Kind {
	case token.Eq, token.NotEq, token.LT, token.LTE, token.GT, token.GTE:
		op := p.current
		p.advance()
		right, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		return binaryExpr(left, op, right), nil
	default:
		return left, nil
	}
}

func binaryExpr(left ast.Expr, op token.Token, right ast.Expr) *ast.BinaryExpr {
	return &ast.BinaryExpr{
		Span:  ast.Span{Start: left.Bounds().Start, End: right.Bounds().End},
		Left:  left,
		Op:    op,
		Right: right,
	}
}
