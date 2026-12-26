package token

import (
	"fmt"
	"testing"
)

func TestLookup(t *testing.T) {
	tests := []struct {
		word string
		want Kind
	}{
		{"SELECT", Select},
		{"sElEcT", Select},
		{"tAbLe", Table},
		{"TRUE", True},
		{"null", Null},
		{"selected", Ident},
		{"from_users", Ident},
		{"age", Ident},
		{"text", Ident},
	}

	for _, tt := range tests {
		if got := Lookup(tt.word); got != tt.want {
			t.Errorf("Lookup(%q) = %d, want %d", tt.word, got, tt.want)
		}
	}
}

func ExampleToken() {
	source := "SeLeCt 'Ира';"
	word := Token{Kind: Lookup(source[:6]), Start: 0, End: 6}
	name := Token{Kind: StringLiteral, Start: 7, End: 15}

	fmt.Println(word.Kind == Select, source[word.Start:word.End])
	fmt.Println(source[name.Start:name.End])
	// Output:
	// true SeLeCt
	// 'Ира'
}
