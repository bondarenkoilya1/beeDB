package lexer_test

import (
	"fmt"
	"testing"

	"beeDB/internal/sql/lexer"
	"beeDB/internal/sql/token"
)

func TestNext(t *testing.T) {
	tests := []struct {
		source string
		want   []token.Token
	}{
		{"", nil},
		{" \t\r\n\v\f", nil},
		{"SeLeCt selected FROM users", []token.Token{
			{Kind: token.Select, Start: 0, End: 6},
			{Kind: token.Ident, Start: 7, End: 15},
			{Kind: token.From, Start: 16, End: 20},
			{Kind: token.Ident, Start: 21, End: 26},
		}},
		{"\t_2\r\nFROM_users select1  ", []token.Token{
			{Kind: token.Ident, Start: 1, End: 3},
			{Kind: token.Ident, Start: 5, End: 15},
			{Kind: token.Ident, Start: 16, End: 23},
		}},
		{"a\x00Ж\xff@from", []token.Token{
			{Kind: token.Ident, Start: 0, End: 1},
			{Kind: token.Illegal, Start: 1, End: 2},
			{Kind: token.Illegal, Start: 2, End: 4},
			{Kind: token.Illegal, Start: 4, End: 5},
			{Kind: token.Illegal, Start: 5, End: 6},
			{Kind: token.From, Start: 6, End: 10},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			l := lexer.New(tt.source)
			for i, want := range tt.want {
				if got := l.Next(); got != want {
					t.Fatalf("token %d: got %+v, want %+v", i, got, want)
				}
			}
			eof := token.Token{Kind: token.EOF, Start: len(tt.source), End: len(tt.source)}
			for range 2 {
				if got := l.Next(); got != eof {
					t.Fatalf("got %+v, want %+v", got, eof)
				}
			}
		})
	}
}

func ExampleLexer_Next() {
	const source = "SeLeCt selected FROM users"
	l := lexer.New(source)
	for {
		tok := l.Next()
		if tok.Kind == token.EOF {
			break
		}
		fmt.Println(source[tok.Start:tok.End], tok.Kind == token.Ident)
	}
	// Output:
	// SeLeCt false
	// selected true
	// FROM false
	// users true
}

func TestSQLTokens(t *testing.T) {
	type part struct {
		kind token.Kind
		text string
	}
	tests := []struct {
		source string
		want   []part
	}{
		{"INSERT INTO users(name,age) VALUES ('Ира, O''Neil) -- /*',-42);", []part{
			{token.Insert, "INSERT"}, {token.Into, "INTO"}, {token.Ident, "users"},
			{token.LParen, "("}, {token.Ident, "name"}, {token.Comma, ","}, {token.Ident, "age"}, {token.RParen, ")"},
			{token.Values, "VALUES"}, {token.LParen, "("}, {token.StringLiteral, "'Ира, O''Neil) -- /*'"},
			{token.Comma, ","}, {token.Minus, "-"}, {token.IntegerLiteral, "42"}, {token.RParen, ")"}, {token.Semicolon, ";"},
		}},
		{"x>=18 AND y<>0 OR z!=001", []part{
			{token.Ident, "x"}, {token.GTE, ">="}, {token.IntegerLiteral, "18"},
			{token.And, "AND"}, {token.Ident, "y"}, {token.NotEq, "<>"}, {token.IntegerLiteral, "0"},
			{token.Or, "OR"}, {token.Ident, "z"}, {token.NotEq, "!="}, {token.IntegerLiteral, "001"},
		}},
		{"= < <= > ! + - * / %", []part{
			{token.Eq, "="}, {token.LT, "<"}, {token.LTE, "<="}, {token.GT, ">"}, {token.Illegal, "!"},
			{token.Plus, "+"}, {token.Minus, "-"}, {token.Asterisk, "*"}, {token.Slash, "/"}, {token.Percent, "%"},
		}},
		{"SELECT/* a\n'b */*-- comment\r\nFROM t--end", []part{
			{token.Select, "SELECT"}, {token.Asterisk, "*"}, {token.From, "FROM"}, {token.Ident, "t"},
		}},
		{"'' '''' 'a''b' '/*x*/' 'a\nb'", []part{
			{token.StringLiteral, "''"}, {token.StringLiteral, "''''"}, {token.StringLiteral, "'a''b'"},
			{token.StringLiteral, "'/*x*/'"}, {token.StringLiteral, "'a\nb'"},
		}},
		{"-- x\r/**/ /*y*/", nil},
		{"'abc''", []part{{token.Illegal, "'abc''"}}},
		{"/*/", []part{{token.Illegal, "/*/"}}},
		{"'", []part{{token.Illegal, "'"}}},
		{"/*", []part{{token.Illegal, "/*"}}},
		{"999999999999999999999999", []part{{token.IntegerLiteral, "999999999999999999999999"}}},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			l := lexer.New(tt.source)
			for i, want := range tt.want {
				got := l.Next()
				if got.Kind != want.kind || tt.source[got.Start:got.End] != want.text {
					t.Fatalf("token %d: got %+v %q, want %d %q", i, got, tt.source[got.Start:got.End], want.kind, want.text)
				}
			}
			end := len(tt.source)
			if got := l.Next(); got != (token.Token{Kind: token.EOF, Start: end, End: end}) {
				t.Fatalf("expected EOF at %d, got %+v", end, got)
			}
		})
	}
}
