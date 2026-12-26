package main

import (
	shared "beeDB"
	"beeDB/cli"
	"beeDB/internal/db"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
	slogctx "github.com/veqryn/slog-context"
)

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
	err = handleFileCommand(d, args[1:])
	if closeErr := d.Close(); closeErr != nil {
		err = errors.Join(err, closeErr)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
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

func handleFileCommand(d *db.Database, args []string) error {
	switch args[0] {
	case "dt":
		if len(args) != 2 {
			return fmt.Errorf("usage: beeDB <db path> dt <table name>")
		}
		return cli.DescribeTable(d.File, args[1])
	case "d":
		if len(args) != 1 {
			return fmt.Errorf("usage: beeDB <db path> d")
		}
		return cli.DescribeTables(d.File)
	default:
		if len(args) != 1 {
			return fmt.Errorf("usage: beeDB <db path> \"<SQL statement>\"")
		}
		return cli.ExecuteSQL(d, args[0])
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
