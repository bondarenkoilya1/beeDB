package cli

import (
	shared "beeDB"
	"beeDB/catalog"
	"fmt"
	"os"
	"text/tabwriter"
)

// DescribeTables prints the system catalog to stdout
func DescribeTables(f *os.File) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	tables, err := catalog.ListTables(f)
	if err != nil {
		return fmt.Errorf("list tables: %w", err)
	}

	if len(tables) == 0 {
		return fmt.Errorf("did not find any tables")
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)

	fmt.Fprintln(w, "Name\tType\tColumns")
	fmt.Fprintln(w, "----\t----\t-------")

	for _, r := range tables {
		fmt.Fprintf(w, "%s\ttable\t%d\n", r.Name, len(r.Cols))
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("print tables: %w", err)
	}

	fmt.Printf("(%d rows)\n", len(tables))

	return nil
}
