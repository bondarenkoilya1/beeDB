package cli

import (
	shared "beeDB"
	"beeDB/catalog"
	"fmt"
	"os"
	"text/tabwriter"
)

func HandleDescribeRelations(path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return fmt.Errorf("open database file %q: %w", path, err)
	}
	defer f.Close()

	return describeRelations(f)
}

// describeRelations prints the system catalog to stdout
func describeRelations(f *os.File) error {
	if f == nil {
		return shared.ErrInvalidFile
	}

	relations, err := catalog.ListRelations(f)
	if err != nil {
		return fmt.Errorf("list relations: %w", err)
	}

	if len(relations) == 0 {
		fmt.Println("Did not find any relations.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)

	fmt.Fprintln(w, "Name\tType\tColumns")
	fmt.Fprintln(w, "----\t----\t-------")

	for _, r := range relations {
		fmt.Fprintf(w, "%s\trelation\t%d\n", r.Name, len(r.Cols))
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("print relations: %w", err)
	}

	fmt.Printf("(%d rows)\n", len(relations))

	return nil
}
