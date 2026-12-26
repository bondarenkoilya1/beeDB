// Package parser builds an AST for a single beeDB SQL statement.
package parser

import (
	"fmt"
	"strings"

	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/internal/diagnostic"
	"beeDB/internal/sql/lexer"
	"beeDB/internal/sql/token"
)

// Error reports a syntax error. Offset is zero-based in bytes. Line and
// Column are one-based, with one column per Unicode code point.
type Error struct {
	Offset   int
	Line     int
	Column   int
	Message  string
	lineText string
}

func (e *Error) Error() string {
	return fmt.Sprintf("SQL parser at %d:%d: %s\n%s\n%s^",
		e.Line, e.Column, e.Message, e.lineText, strings.Repeat(" ", e.Column-1))
}

type parser struct {
	source  string
	lexer   *lexer.Lexer
	current token.Token // First token not yet consumed by the parser.
	depth   int         // Nested parentheses and prefix operators.
}

// Parse accepts one statement with an optional semicolon.
// Parsing never executes a statement.
func Parse(source string) (ast.Statement, error) {
	p := parser{source: source, lexer: lexer.New(source)}
	p.advance()
	stmt, err := p.parseStatement()
	if err != nil {
		return nil, err
	}
	p.match(token.Semicolon)
	if !p.check(token.EOF) {
		return nil, p.expected("end of input")
	}
	return stmt, nil
}

func (p *parser) advance() {
	p.current = p.lexer.Next()
}

func (p *parser) check(kind token.Kind) bool {
	return p.current.Kind == kind
}

func (p *parser) match(kind token.Kind) bool {
	if !p.check(kind) {
		return false
	}
	p.advance()
	return true
}

// expect returns the consumed token so the caller can keep its source span.
func (p *parser) expect(kind token.Kind, description string) (token.Token, error) {
	t := p.current
	if !p.match(kind) {
		return token.Token{}, p.expected(description)
	}
	return t, nil
}

func (p *parser) expected(want string) error {
	if err := p.lexer.Err(); err != nil {
		return err
	}
	t := p.current
	got := "end of input"
	if t.Kind != token.EOF {
		got = fmt.Sprintf("%q", p.source[t.Start:t.End])
	}
	return p.syntaxError(fmt.Sprintf("expected %s, got %s", want, got))
}

func (p *parser) syntaxError(message string) error {
	t := p.current
	line, column, excerpt := diagnostic.Locate(p.source, t.Start)
	return &Error{
		Offset: t.Start, Line: line, Column: column,
		Message:  message,
		lineText: excerpt,
	}
}

func (p *parser) parseStatement() (ast.Statement, error) {
	switch p.current.Kind {
	case token.Create:
		return p.parseCreateTable()
	case token.Insert:
		return p.parseInsert()
	case token.Select:
		return p.parseSelect()
	case token.Update:
		return p.parseUpdate()
	case token.Delete:
		return p.parseDelete()
	case token.Drop:
		return p.parseDropTable()
	default:
		return nil, p.expected("CREATE, DROP, INSERT, SELECT, UPDATE or DELETE")
	}
}

func (p *parser) parseIdent() (ast.Ident, error) {
	t, err := p.expect(token.Ident, "identifier")
	if err != nil {
		return ast.Ident{}, err
	}
	return ast.Ident{
		Span: ast.Span{Start: t.Start, End: t.End},
		Name: p.source[t.Start:t.End],
	}, nil
}

func (p *parser) parseTableName() (ast.Ident, error) {
	if _, err := p.expect(token.Table, "TABLE"); err != nil {
		return ast.Ident{}, err
	}
	return p.parseIdent()
}

// DropTable = "DROP" "TABLE" Ident .
func (p *parser) parseDropTable() (ast.Statement, error) {
	start := p.current.Start
	p.advance() // parseStatement already matched DROP.
	name, err := p.parseTableName()
	if err != nil {
		return nil, err
	}
	return &ast.DropTable{
		Span:  ast.Span{Start: start, End: name.End},
		Table: name,
	}, nil
}
