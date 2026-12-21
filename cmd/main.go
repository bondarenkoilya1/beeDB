package main

import (
	shared "beeDB"
	"beeDB/catalog"
	"beeDB/cli"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/lmittmann/tint"
	slogctx "github.com/veqryn/slog-context"
)

/*
	CRUD of create_relation

create (psql: CREATE TABLE): should add complete relation to the file and write its short version to the catalog
  - write relation list numbers to the catalog

update (psql: ALTER): should edit at two places as well
  - edit relation list numbers at catalog

read (psql: SELECT): should read all pages of specific relation: gather its data and log it

delete (psql: DELETE TABLE): should clear pages and remove data from cat
  - decide what to do with empty pages
*/

func main() {
	initLogger(shared.IsProduction)

	args := os.Args[1:]
	if len(args) == 0 {
		shared.UsageError(shared.ErrInvalidArgumentCount)
	}

	// HERE WE NEVER GET FILE PATH
	// noFile syntax: <command> <other>
	noFileCommands := []string{"-h", "--help", "create-database"}
	isNoFileCommand := slices.Contains(noFileCommands, args[0])
	if isNoFileCommand {
		parseNoFileCommand(args)
		return
	}

	// HERE WE 100% GET FILE PATH BECAUSE COMMAND IS FILE-ORIENTED
	// fileSyntax: <path> <command> <other>
	filepath := args[0]
	args = args[1:]
	f, err := os.OpenFile(filepath, os.O_RDWR, 0)
	if err != nil {
		shared.UsageError(fmt.Errorf("open file: %v", err))
	}
	defer f.Close()

	relations, err := catalog.ListRelations(f)
	if err != nil {
		shared.UsageError(fmt.Errorf("list relations: %v", err))
	}

	db := &shared.Database{
		File:          f,
		RelationNames: make(map[string]struct{}, len(relations)),
	}

	for _, r := range relations {
		if _, exists := db.RelationNames[r.Name]; exists {
			shared.UsageError(fmt.Errorf("duplicate relation: %s, cannot open db %s", r.Name, f.Name()))
			return
		}

		db.RelationNames[r.Name] = struct{}{}
	}

	parseFileCommand(db, args)
}

func parseNoFileCommand(args []string) {
	switch args[0] {
	case "-h", "--help":
		if len(args) != 1 {
			shared.UsageError(shared.ErrInvalidArgumentCount)
		}
		fmt.Print(shared.Man)
		return
	case "create-database":
		cli.HandleCreateDB(args[1:])
	default:
		shared.UsageError(fmt.Errorf("%w: %q", shared.ErrUnknownCommand, args[0]))
	}
}

// We do not get our file within args. They start from <command> ...
func parseFileCommand(db *shared.Database, args []string) {
	if strings.HasPrefix(args[0], "CREATE RELATION") {
		if len(args) != 1 {
			shared.UsageError(fmt.Errorf("usage: create-relation <path> <command>"))
			return
		}
		if err := cli.HandleCreateRelation(db, args[0]); err != nil {
			slog.Error("create relation failed", "err", err)
			os.Exit(1)
		}
		return
	}

	switch args[0] {
	case "dt":
		if len(args) != 1 {
			shared.UsageError(fmt.Errorf("usage: <db path> dt"))
			return
		}
		if err := cli.DescribeRelations(db.File); err != nil {
			slog.Error("describe relation failed", "err", err)
			os.Exit(1)
		}
	case "d":

	default:
		shared.UsageError(fmt.Errorf("%w: %q", shared.ErrUnknownCommand, args[0]))
	}
}

func initLogger(production bool) {
	var h slog.Handler

	if production {
		h = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		h = tint.NewTextHandler(os.Stdout, &tint.Options{
			Level:      slog.LevelDebug,
			TimeFormat: time.Kitchen,
		})
	}

	slog.SetDefault(slog.New(slogctx.NewHandler(h, nil)))
}
