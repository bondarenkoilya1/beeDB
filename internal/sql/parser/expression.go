package parser

import (
	"slices"

	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/token"
)

// Each level delegates operands to the next tighter precedence level.
func (p *parser) parseExpr() (ast.Expr, error) {
	return p.parseChain(p.parseAnd, token.Or)
}

func (p *parser) parseAnd() (ast.Expr, error) {
	return p.parseChain(p.parseNot, token.And)
}

func (p *parser) parseNot() (ast.Expr, error) {
	if p.check(token.Not) {
		return p.parsePrefix(p.parseNot)
	}
	return p.parseComparison()
}

// Comparison = Sum [ CompareOp Sum ]. A second comparison is a syntax error.
func (p *parser) parseComparison() (ast.Expr, error) {
	left, err := p.parseSum()
	if err != nil {
		return nil, err
	}
	switch p.current.Kind {
	case token.Eq, token.NotEq, token.LT, token.LTE, token.GT, token.GTE:
		op := p.current
		p.advance()
		right, err := p.parseSum()
		if err != nil {
			return nil, err
		}
		return binaryExpr(left, op, right), nil
	default:
		return left, nil
	}
}

func (p *parser) parseSum() (ast.Expr, error) {
	return p.parseChain(p.parseProduct, token.Plus, token.Minus)
}

func (p *parser) parseProduct() (ast.Expr, error) {
	return p.parseChain(p.parseUnary, token.Asterisk, token.Slash, token.Percent)
}

// Fold equal-precedence operators left to right: a - b - c becomes (a - b) - c.
func (p *parser) parseChain(operand func() (ast.Expr, error), ops ...token.Kind) (ast.Expr, error) {
	left, err := operand()
	if err != nil {
		return nil, err
	}
	for slices.Contains(ops, p.current.Kind) {
		op := p.current
		p.advance()
		right, err := operand()
		if err != nil {
			return nil, err
		}
		left = binaryExpr(left, op, right)
	}
	return left, nil
}

func binaryExpr(left ast.Expr, op token.Token, right ast.Expr) *ast.BinaryExpr {
	return &ast.BinaryExpr{
		Span:  ast.Span{Start: left.Bounds().Start, End: right.Bounds().End},
		Left:  left,
		Op:    op,
		Right: right,
	}
}

func (p *parser) parseUnary() (ast.Expr, error) {
	if p.check(token.Plus) || p.check(token.Minus) {
		return p.parsePrefix(p.parseUnary)
	}
	if p.check(token.LParen) {
		open := p.current
		inner, err := p.parseNested(p.parseExpr)
		if err != nil {
			return nil, err
		}
		close, err := p.expect(token.RParen, "')'")
		if err != nil {
			return nil, err
		}
		return &ast.ParenExpr{
			Span:  ast.Span{Start: open.Start, End: close.End},
			Inner: inner,
		}, nil
	}
	return p.parseAtom()
}

// Shared by expression primaries and the more restrictive INSERT values.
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

func (p *parser) parsePrefix(operand func() (ast.Expr, error)) (ast.Expr, error) {
	op := p.current
	value, err := p.parseNested(operand)
	if err != nil {
		return nil, err
	}
	return &ast.UnaryExpr{
		Span:    ast.Span{Start: op.Start, End: value.Bounds().End},
		Op:      op,
		Operand: value,
	}, nil
}

// Consume the opening parenthesis or prefix operator before descending.
func (p *parser) parseNested(parse func() (ast.Expr, error)) (ast.Expr, error) {
	const maxDepth = 256
	if p.depth >= maxDepth {
		return nil, p.syntaxError("expression nesting limit exceeded")
	}
	p.advance()
	p.depth++
	defer func() { p.depth-- }()
	return parse()
}
