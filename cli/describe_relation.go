package cli

import (
	shared "beeDB"
	"beeDB/catalog"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

func DescribeRelation(f *os.File, name string) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	relations, err := catalog.ListRelations(f)
	if err != nil {
		return fmt.Errorf("list relations: %w", err)
	}

	name = strings.ToLower(strings.TrimSpace(name))
	idx := -1
	for i, relation := range relations {
		if relation.Name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("did not find any relation named %q", name)
	}
	found := relations[idx]

	fmt.Printf("Table %q\n", found.Name)

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 1, ' ', 0)
	fmt.Fprintln(w, "Column\t| Type")
	fmt.Fprintln(w, "------\t+ ----")
	for _, col := range found.Cols {
		fmt.Fprintf(w, "%s\t| %v\n", col.Name, col.DataType)
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("print relation %q: %w", found.Name, err)
	}

	return nil
}
