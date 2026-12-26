package lexer_test

import (
	"errors"
	"testing"

	"beeDB/internal/sql/lexer"
	"beeDB/internal/sql/token"
)

func TestLexerError(t *testing.T) {
	for _, tt := range []struct {
		source               string
		offset, line, column int
		message              string
	}{
		{"SELECT\n  'Ира", 9, 2, 3, "unterminated string literal"},
		{"SELECT\r\n/* missing\nend", 8, 2, 1, "unterminated block comment"},
		{"'Ира' @", 9, 1, 7, "unexpected character '@'"},
		{"a\rb\r\n\t!", 6, 3, 2, "expected '=' after '!'"},
		{"\xff", 0, 1, 1, "invalid UTF-8 byte 0xff"},
		{"\x00", 0, 1, 1, "unexpected character '\\x00'"},
	} {
		t.Run(tt.source, func(t *testing.T) {
			l := lexer.New(tt.source)
			for {
				tok := l.Next()
				if tok.Kind == token.EOF {
					t.Fatal("missing illegal token")
				}
				if tok.Kind == token.Illegal {
					if tok.Start != tt.offset {
						t.Fatalf("illegal token starts at %d", tok.Start)
					}
					break
				}
			}
			var e *lexer.Error
			if !errors.As(l.Err(), &e) {
				t.Fatalf("expected lexer.Error, got %v", l.Err())
			}
			if e.Offset != tt.offset || e.Line != tt.line || e.Column != tt.column || e.Message != tt.message {
				t.Fatalf("unexpected error at byte %d: %v", e.Offset, e)
			}
		})
	}
}

func TestLexerRecovery(t *testing.T) {
	l := lexer.New("SELECT\r\n\t'Ира' @ ! FROM")
	for _, want := range []token.Kind{token.Select, token.StringLiteral} {
		if got := l.Next(); got.Kind != want || l.Err() != nil {
			t.Fatalf("got %+v, %v", got, l.Err())
		}
	}
	for _, want := range []token.Kind{token.Illegal, token.Illegal, token.From, token.EOF} {
		if got := l.Next(); got.Kind != want {
			t.Fatalf("got %+v, want %d", got, want)
		}
		const message = "SQL lexer at 2:8: unexpected character '@'\n 'Ира' @ ! FROM\n       ^"
		if err := l.Err(); err == nil || err.Error() != message {
			t.Fatalf("got %v, want %s", err, message)
		}
	}
}

func FuzzLexerProgress(f *testing.F) {
	for _, s := range []string{"", "SELECT 'Ира' /*ok*/;", "-- eof", "'a''", "/*/", "!>=\x00\xff", "\r\n\t@", "Жx"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, source string) {
		l := lexer.New(source)
		end := 0
		firstError := -1
		for {
			tok := l.Next()
			if tok.Kind == token.EOF {
				if tok.Start != len(source) || tok.End != len(source) || l.Next() != tok {
					t.Fatalf("unstable or misplaced EOF: %+v", tok)
				}
				break
			}
			if tok.Start < end || tok.End <= tok.Start || tok.End > len(source) {
				t.Fatalf("invalid range after byte %d: %+v", end, tok)
			}
			end = tok.End
			if tok.Kind == token.Illegal && firstError < 0 {
				firstError = tok.Start
			}
		}
		var e *lexer.Error
		if firstError < 0 {
			if l.Err() != nil {
				t.Fatal(l.Err())
			}
		} else if !errors.As(l.Err(), &e) || e.Offset != firstError {
			t.Fatalf("first illegal byte %d, got %v", firstError, l.Err())
		}
	})
}
