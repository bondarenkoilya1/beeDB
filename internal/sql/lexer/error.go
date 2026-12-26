package lexer

import (
	"beeDB/internal/sql/internal/diagnostic"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Error identifies the start of an illegal token. Offset counts bytes from
// zero. Line and Column count lines and Unicode code points from one.
type Error struct {
	Offset   int
	Line     int
	Column   int
	Message  string
	lineText string
}

func (e *Error) Error() string {
	return fmt.Sprintf("SQL lexer at %d:%d: %s\n%s\n%s^",
		e.Line, e.Column, e.Message, e.lineText, strings.Repeat(" ", e.Column-1))
}

// Err returns the first lexical error, even after scanning reaches EOF.
func (l *Lexer) Err() error {
	if l.err == nil {
		return nil
	}
	return l.err
}

func scanError(source string, start int) *Error {
	line, column, excerpt := diagnostic.Locate(source, start)
	return &Error{
		Offset: start, Line: line, Column: column,
		Message: illegalMessage(source[start:]), lineText: excerpt,
	}
}

func illegalMessage(s string) string {
	switch s[0] {
	case '\'':
		return "unterminated string literal"
	case '/':
		return "unterminated block comment"
	case '!':
		return "expected '=' after '!'"
	}
	r, width := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError && width == 1 {
		return fmt.Sprintf("invalid UTF-8 byte 0x%02x", s[0])
	}
	return fmt.Sprintf("unexpected character %q", r)
}
