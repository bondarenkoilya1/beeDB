package main

import (
	shared "beeDB"
	"beeDB/cli"
	"beeDB/internal/db"
	"beeDB/relation"
	"fmt"
	"log/slog"
	"os"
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

// todo: drop database deletes file

func main() {
	initLogger(shared.IsProduction)

	args := os.Args[1:]
	if len(args) == 0 {
		shared.UsageError(shared.ErrInvalidArgumentCount)
	}

	if handleNoFileCommand(args) {
		return
	}

	if len(args) < 2 {
		shared.UsageError(shared.ErrInvalidArgumentCount)
		return
	}

	d, err := db.Open(args[0])
	if err != nil {
		shared.UsageError(fmt.Errorf("open db %s: %v", args[0], err))
	}
	defer d.Close()

	handleFileCommand(d, args[1:])
}

func handleNoFileCommand(args []string) bool {
	switch args[0] {
	case "-h", "--help":
		if len(args) != 1 {
			shared.UsageError(shared.ErrInvalidArgumentCount)
		}
		fmt.Print(shared.Man)
		return true
	case "create-database":
		cli.HandleCreateDB(args[1:])
		return true
	}
	return false
}

func handleFileCommand(d *db.Database, args []string) {
	if len(args) == 2 && args[0] == "a" && args[1] == "b" {
		incoming, err := relation.ParseInsert(
			"INSERT INTO ava (sex, age) VALUES (male, 21);",
		)
		if err != nil {
			slog.Error("parse failed", "err", err)
			return
		}

		fields, err := cli.Binder(d.File, incoming)
		if err != nil {
			slog.Error("bind failed", "err", err)
			return
		}

		for _, field := range fields {
			fmt.Printf("[%s]", field.Value)
		}
		return
	}

	if strings.HasPrefix(args[0], "CREATE RELATION") {
		if len(args) != 1 {
			shared.UsageError(fmt.Errorf("usage: create-relation <path> <command>"))
			return
		}
		if err := cli.HandleCreateRelation(d, args[0]); err != nil {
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
		if err := cli.DescribeRelations(d.File); err != nil {
			slog.Error("describe relations failed", "err", err)
			os.Exit(1)
		}
	case "d":
		if len(args) != 2 {
			shared.UsageError(fmt.Errorf("usage: <db path> d <relation name>"))
			return
		}
		if err := cli.DescribeRelation(d.File, args[1]); err != nil {
			slog.Error("describe relation failed", "err", err)
			os.Exit(1)
		}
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
