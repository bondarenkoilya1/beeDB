package cli

import (
	"beeDB/internal/db"
	"beeDB/internal/sql/ast"
	"beeDB/internal/sql/parser"
	"fmt"
)

// ExecuteSQL parses exactly one statement before the first database mutation.
func ExecuteSQL(d *db.Database, sql string) error {
	stmt, err := parser.Parse(sql)
	if err != nil {
		return err
	}
	switch s := stmt.(type) {
	case *ast.CreateTable:
		return HandleCreateTable(d, s)
	case *ast.Insert:
		return Insert(d, s)
	case *ast.Select:
		return fmt.Errorf("SELECT execution is not implemented")
	case *ast.Update:
		return fmt.Errorf("UPDATE execution is not implemented")
	case *ast.Delete:
		return fmt.Errorf("DELETE execution is not implemented")
	case *ast.DropTable:
		return fmt.Errorf("DROP TABLE execution is not implemented")
	default:
		return fmt.Errorf("unknown statement %T", stmt)
	}
}
