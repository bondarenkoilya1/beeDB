// Package ast represents parsed beeDB SQL before catalog lookup and type checking.
package ast

import "beeDB/internal/sql/token"

// Span is a half-open byte range in the original SQL: source[Start:End].
type Span struct {
	Start int
	End   int
}

func (s Span) Bounds() Span { return s }

// Statement spans exclude the optional trailing semicolon.
type Statement interface {
	Bounds() Span
	statement()
}

type Expr interface {
	Bounds() Span
	expression()
}

// Ident keeps the original spelling. Name resolution happens during binding.
type Ident struct {
	Span
	Name string
}

// Literal retains the original spelling, including quotes and doubled apostrophes.
// Kind is IntegerLiteral, StringLiteral, True, False or Null.
type Literal struct {
	Span
	Kind token.Kind
	Raw  string
}

// ParenExpr includes both parentheses in its span. Inner keeps its own bounds.
type ParenExpr struct {
	Span
	Inner Expr
}

type UnaryExpr struct {
	Span
	Op      token.Token
	Operand Expr
}

type BinaryExpr struct {
	Span
	Left  Expr
	Op    token.Token
	Right Expr
}

func (Ident) expression()       {}
func (*Literal) expression()    {}
func (*ParenExpr) expression()  {}
func (*UnaryExpr) expression()  {}
func (*BinaryExpr) expression() {}

type ColumnDef struct {
	Name     Ident
	TypeName Ident
}

type CreateTable struct {
	Span
	Table   Ident
	Columns []ColumnDef
}

type DropTable struct {
	Span
	Table Ident
}

// Insert holds one VALUES row. Bare names in legacy scripts remain Ident
// nodes so the binder can interpret them in the context of INSERT.
type Insert struct {
	Span
	Table   Ident
	Columns []Ident
	Values  []Expr
}

// Select projects either all columns (Star) or a non-empty list of names.
// A nil Where means the query has no filter.
type Select struct {
	Span
	Table   Ident
	Star    bool
	Columns []Ident
	Where   Expr
}

type Assignment struct {
	Column Ident
	Value  Expr
}

type Update struct {
	Span
	Table       Ident
	Assignments []Assignment
	Where       Expr
}

type Delete struct {
	Span
	Table Ident
	Where Expr
}

func (*CreateTable) statement() {}
func (*DropTable) statement()   {}
func (*Insert) statement()      {}
func (*Select) statement()      {}
func (*Update) statement()      {}
func (*Delete) statement()      {}
