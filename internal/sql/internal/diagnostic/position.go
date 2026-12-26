// Package diagnostic locates SQL errors in the original source.
package diagnostic

import (
	"strings"
	"unicode/utf8"
)

// Locate converts a token's byte offset into a one-based line and column
// and a printable source line. A CRLF pair counts as one newline.
func Locate(source string, start int) (line, column int, excerpt string) {
	line = 1
	begin := 0
	for i := 0; i < start; i++ {
		switch source[i] {
		case '\r':
			if i+1 < start && source[i+1] == '\n' {
				i++
			}
		case '\n':
		default:
			continue
		}
		line++
		begin = i + 1
	}
	end := len(source)
	if n := strings.IndexAny(source[start:], "\r\n"); n >= 0 {
		end = start + n
	}
	// Render tabs and control bytes in one column, matching the reported position.
	excerpt = strings.Map(func(r rune) rune {
		if r < ' ' || r == 127 {
			return ' '
		}
		return r
	}, source[begin:end])
	return line, utf8.RuneCountInString(source[begin:start]) + 1, excerpt
}
