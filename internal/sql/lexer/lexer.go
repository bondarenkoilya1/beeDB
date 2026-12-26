// Package lexer scans beeDB SQL one token at a time.
package lexer

import (
	"strings"
	"unicode/utf8"

	"beeDB/internal/sql/token"
)

type Lexer struct {
	source string
	pos    int // Byte offset of the first unread character.
	err    *Error
}

func New(source string) *Lexer {
	return &Lexer{source: source}
}

// peek returns zero at EOF. Check pos against len(source) to distinguish a NUL byte.
func (l *Lexer) peek() byte {
	if l.pos == len(l.source) {
		return 0
	}
	return l.source[l.pos]
}

// advance consumes one byte. The caller checks for EOF first.
func (l *Lexer) advance() {
	l.pos++
}

// match consumes the next byte only if it matches c.
func (l *Lexer) match(c byte) bool {
	if l.pos == len(l.source) || l.peek() != c {
		return false
	}
	l.advance()
	return true
}

// Next skips whitespace and comments, then returns one token.
// Repeated calls at EOF are stable.
func (l *Lexer) Next() token.Token {
	for {
		l.skipWhitespace()
		start := l.pos
		if start == len(l.source) {
			return token.Token{Kind: token.EOF, Start: start, End: start}
		}

		kind := l.scanToken()
		if kind == token.Comment {
			continue
		}
		if kind == token.Illegal && l.err == nil {
			l.err = scanError(l.source, start)
		}
		return token.Token{Kind: kind, Start: start, End: l.pos}
	}
}

func (l *Lexer) scanToken() token.Kind {
	start := l.pos
	c := l.peek()
	l.advance()
	switch c {
	case '(':
		return token.LParen
	case ')':
		return token.RParen
	case ';':
		return token.Semicolon
	case ',':
		return token.Comma
	case '*':
		return token.Asterisk
	case '+':
		return token.Plus
	case '%':
		return token.Percent
	case '=':
		return token.Eq
	case '<':
		if l.match('=') {
			return token.LTE
		}
		if l.match('>') {
			return token.NotEq
		}
		return token.LT
	case '>':
		if l.match('=') {
			return token.GTE
		}
		return token.GT
	case '!':
		if l.match('=') {
			return token.NotEq
		}
		return token.Illegal
	case '-':
		if !l.match('-') {
			return token.Minus
		}
		for l.pos < len(l.source) && l.peek() != '\n' && l.peek() != '\r' {
			l.advance()
		}
		return token.Comment
	case '/':
		if !l.match('*') {
			return token.Slash
		}
		end := strings.Index(l.source[l.pos:], "*/")
		if end < 0 {
			l.pos = len(l.source)
			return token.Illegal
		}
		l.pos += end + 2
		return token.Comment
	case '\'':
		return l.scanString()
	}

	if isDigit(c) {
		for isDigit(l.peek()) {
			l.advance()
		}
		return token.IntegerLiteral
	}
	if isIdentStart(c) {
		for isIdentPart(l.peek()) {
			l.advance()
		}
		return token.Lookup(l.source[start:l.pos])
	}

	_, width := utf8.DecodeRuneInString(l.source[start:])
	l.pos = start + width
	return token.Illegal
}

// The opening quote has already been consumed. Two quotes inside a
// literal represent one quote in its value. Keep the original spelling.
func (l *Lexer) scanString() token.Kind {
	for l.pos < len(l.source) {
		if !l.match('\'') {
			l.advance()
			continue
		}
		if !l.match('\'') {
			return token.StringLiteral
		}
	}
	return token.Illegal
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

func (l *Lexer) skipWhitespace() {
	for {
		switch l.peek() {
		case ' ', '\t', '\n', '\r', '\v', '\f':
			l.advance()
		default:
			return
		}
	}
}

func isIdentStart(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || isDigit(c)
}
