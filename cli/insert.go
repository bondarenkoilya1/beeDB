package cli

import (
	"beeDB/catalog"
	"beeDB/internal/db"
	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/token"
	"beeDB/table"
	"fmt"
	"os"
	"strings"
)

// Insert validates the row and prints fields in schema order until row storage is available.
func Insert(d *db.Database, stmt *ast.Insert) error {
	fields, err := bindInsert(d.File, stmt)
	if err != nil {
		return fmt.Errorf("bind insert: %w", err)
	}
	for _, value := range fields {
		fmt.Fprintf(os.Stdout, "[%s]", value)
	}
	fmt.Fprintln(os.Stdout)
	return nil
}

func bindInsert(f *os.File, stmt *ast.Insert) ([]string, error) {
	if len(stmt.Columns) != len(stmt.Values) {
		return nil, fmt.Errorf("column/value count mismatch: %d vs %d", len(stmt.Columns), len(stmt.Values))
	}
	tables, err := catalog.ListTables(f)
	if err != nil {
		return nil, fmt.Errorf("list tables: %w", err)
	}
	name := strings.ToLower(stmt.Table.Name)
	for _, target := range tables {
		if target.Name == name {
			return bindFields(target, stmt)
		}
	}
	return nil, fmt.Errorf("table not found: %s", name)
}

func bindFields(target table.Table, stmt *ast.Insert) ([]string, error) {
	indexes := make(map[string]int, len(target.Cols))
	for i, col := range target.Cols {
		indexes[col.Name] = i
	}

	fields := make([]string, len(target.Cols))
	seen := make([]bool, len(target.Cols))
	for i, col := range stmt.Columns {
		name := strings.ToLower(col.Name)
		idx, exists := indexes[name]
		if !exists {
			return nil, fmt.Errorf("column not found: %s", name)
		}
		if seen[idx] {
			return nil, fmt.Errorf("duplicate column: %s", name)
		}
		seen[idx] = true
		value, err := bindValue(target.Cols[idx].DataType, stmt.Values[i])
		if err != nil {
			return nil, fmt.Errorf("column %s: %w", name, err)
		}
		fields[idx] = value
	}
	return fields, nil
}

func bindValue(typ table.DataType, expr ast.Expr) (string, error) {
	switch v := expr.(type) {
	case ast.Ident:
		// Existing scripts use unquoted single-word text values.
		if typ == table.TypeText {
			return v.Name, nil
		}
	case *ast.Literal:
		switch v.Kind {
		case token.Null:
			return "NULL", nil
		case token.StringLiteral:
			if typ == table.TypeText {
				return strings.ReplaceAll(v.Raw[1:len(v.Raw)-1], "''", "'"), nil
			}
		case token.IntegerLiteral:
			if typ == table.TypeInteger {
				return v.Raw, nil
			}
		case token.True, token.False:
			if typ == table.TypeBool {
				return strings.ToLower(v.Raw), nil
			}
		}
	case *ast.UnaryExpr:
		n, ok := v.Operand.(*ast.Literal)
		if ok && n.Kind == token.IntegerLiteral && typ == table.TypeInteger {
			switch v.Op.Kind {
			case token.Minus:
				return "-" + n.Raw, nil
			case token.Plus:
				return "+" + n.Raw, nil
			}
		}
	}
	return "", fmt.Errorf("expected %s", typ)
}
