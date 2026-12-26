package token

import "strings"

type Kind uint8

const (
	Illegal Kind = iota
	EOF
	Comment

	Ident
	IntegerLiteral
	StringLiteral

	Comma
	Semicolon
	LParen
	RParen
	Asterisk
	Plus
	Minus
	Slash
	Percent

	Eq
	NotEq
	LT
	LTE
	GT
	GTE

	Create
	Table
	Drop
	Insert
	Into
	Values
	Select
	From
	Where
	Update
	Set
	Delete
	And
	Or
	Not
	True
	False
	Null
)

// Start and End are byte offsets. The original spelling is source[Start:End].
type Token struct {
	Kind  Kind
	Start int
	End   int
}

var keywords = map[string]Kind{
	"CREATE": Create,
	"TABLE":  Table,
	"DROP":   Drop,
	"INSERT": Insert,
	"INTO":   Into,
	"VALUES": Values,
	"SELECT": Select,
	"FROM":   From,
	"WHERE":  Where,
	"UPDATE": Update,
	"SET":    Set,
	"DELETE": Delete,
	"AND":    And,
	"OR":     Or,
	"NOT":    Not,
	"TRUE":   True,
	"FALSE":  False,
	"NULL":   Null,
}

// Lookup classifies a complete unquoted word. Type names are resolved in column definitions.
func Lookup(word string) Kind {
	if kind, ok := keywords[strings.ToUpper(word)]; ok {
		return kind
	}
	return Ident
}
