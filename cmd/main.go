package main

import (
	shared "beeDB"
	"beeDB/cli"
	"beeDB/relation"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
	slogctx "github.com/veqryn/slog-context"
)

// todo: create shared type for our file like { Database *os.File }

/*
4. TODO: Guess we need CRUD for create_db?
*/

/* TODO: CRUD of create_relation

create (psql: CREATE TABLE): should add complete relation to the file and write its short version to the catalog
		 + write relation list numbers to the catalog

update (psql: ALTER): should edit at two places as well
		 + edit relation list numbers at catalog

read (psql: SELECT): should read all pages of specific relation: gather its data and log it

delete (psql: DELETE TABLE): should clear pages and remove data from cat
		 + decide what to do with empty pages
*/

// main is responsible for:
// 1. creation of file if arg did send invalid filename and pass to write()
// 2. formatting content string and splitting by pseudo-strings'
func main() {
	cfg := initConfig()
	initLogger(cfg.IsProduction)
	args := os.Args[1:]

	if len(args) == 0 {
		shared.UsageError(shared.ErrInvalidArgumentCount)
	}

	switch args[0] {
	case "-h", "--help":
		if len(args) != 1 {
			shared.UsageError(shared.ErrInvalidArgumentCount)
		}
		fmt.Print(shared.Man)
		return
	case "create-database":
		cli.HandleCreateDB(args[1:])
	case "create-relation":
		if len(args) != 2 || args[1] == "" {
			shared.UsageError(fmt.Errorf("usage: create-relation <path>"))
			return
		}
		r := relation.Relation{
			Name: "fycj",
			Cols: []relation.Column{
				{Name: "Sus", DataType: relation.TypeBool},
				{Name: "bu", DataType: relation.TypeInteger},
				{Name: "text", DataType: relation.TypeText},
			},
		}

		//args: "[relation:ava;cells:{a:0}]"
		if err := cli.HandleCreateRelation(args[1], r); err != nil {
			slog.Error("create relation failed", "err", err)
			os.Exit(1)
		}
	case "dt":
		if len(args) != 2 || args[1] == "" {
			shared.UsageError(fmt.Errorf("usage: dt <path>"))
			return
		}
		if err := cli.HandleDescribeRelations(args[1]); err != nil {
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

type Config struct {
	IsProduction bool
	AppName      string
}

func initConfig() Config {
	return Config{
		IsProduction: os.Getenv("PRODUCTION") == "true",
		AppName:      os.Getenv("APP_NAME"),
	}
}
