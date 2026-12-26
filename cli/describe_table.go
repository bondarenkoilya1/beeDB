package cli

import (
	shared "beeDB"
	"beeDB/catalog"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

func DescribeTable(f *os.File, name string) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	tables, err := catalog.ListTables(f)
	if err != nil {
		return fmt.Errorf("list tables: %w", err)
	}

	name = strings.ToLower(strings.TrimSpace(name))
	idx := -1
	for i, table := range tables {
		if table.Name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("did not find any table named %q", name)
	}
	found := tables[idx]

	fmt.Printf("Table %q\n", found.Name)

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 1, ' ', 0)
	fmt.Fprintln(w, "Column\t| Type")
	fmt.Fprintln(w, "------\t+ ----")
	for _, col := range found.Cols {
		fmt.Fprintf(w, "%s\t| %v\n", col.Name, col.DataType)
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("print table %q: %w", found.Name, err)
	}

	return nil
}
