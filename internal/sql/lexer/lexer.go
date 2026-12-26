// Package lexer scans beeDB SQL one token at a time.
package lexer

import (
	"unicode/utf8"

	"beeDB/internal/sql/token"
)

type Lexer struct {
	source string
	pos    int // Byte offset of the first unread character.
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

// Next skips whitespace and classifies a complete unquoted word.
func (l *Lexer) Next() token.Token {
	l.skipWhitespace()
	start := l.pos
	if start == len(l.source) {
		return token.Token{Kind: token.EOF, Start: start, End: start}
	}
	if isIdentStart(l.peek()) {
		l.advance()
		for isIdentPart(l.peek()) {
			l.advance()
		}
		return token.Token{Kind: token.Lookup(l.source[start:l.pos]), Start: start, End: l.pos}
	}
	_, width := utf8.DecodeRuneInString(l.source[start:])
	l.pos += width
	return token.Token{Kind: token.Illegal, Start: start, End: l.pos}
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
