package cli

import (
	"beeDB/catalog"
	"beeDB/internal/db"
	"beeDB/internal/sql/ast"
	"beeDB/storage"
	"beeDB/table"
	"fmt"
	"strings"
)

func HandleCreateTable(d *db.Database, stmt *ast.CreateTable) error {
	name := strings.ToLower(stmt.Table.Name)
	if _, exists := d.TableNames[name]; exists {
		return fmt.Errorf("table %s already exists", name)
	}

	schema := table.Table{Name: name, Cols: make([]table.Column, 0, len(stmt.Columns))}
	seen := make(map[string]bool, len(stmt.Columns))
	for _, col := range stmt.Columns {
		column := strings.ToLower(col.Name.Name)
		if seen[column] {
			return fmt.Errorf("duplicate column: %s", column)
		}
		seen[column] = true
		typ, err := table.ParseDataType(col.TypeName.Name)
		if err != nil {
			return fmt.Errorf("column %s: %w: %s", column, err, col.TypeName.Name)
		}
		schema.Cols = append(schema.Cols, table.Column{Name: column, DataType: typ})
	}
	encoded, err := table.EncodeSchema(schema)
	if err != nil {
		return fmt.Errorf("encode table: %w", err)
	}
	if len(encoded) > storage.PayloadSize-storage.SlotSize {
		return storage.ErrPageFull
	}
	if _, err := storage.AllocPage(d.File, storage.PageData); err != nil {
		return fmt.Errorf("allocate data page: %w", err)
	}
	if err := catalog.AddTable(d.File, encoded); err != nil {
		return fmt.Errorf("add table to catalog: %w", err)
	}
	d.TableNames[name] = struct{}{}
	return nil
}
