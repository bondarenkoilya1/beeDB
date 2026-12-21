package shared

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type Database struct {
	File          *os.File
	RelationNames map[string]struct{}
}

type PageID uint32

const (
	MaxPathLen = 4 * 1024 // 4 KiB
	AppName    = "beeDB"
)

// IsProduction is a config part, but for now has no sense (only one variable)
var IsProduction = os.Getenv("PRODUCTION") == "true"

var (
	ErrInvalidPath          = errors.New("invalid path")
	ErrInvalidArgumentCount = errors.New("invalid argument count")
	ErrUnknownCommand       = errors.New("unknown command")
	ErrInvalidFile          = errors.New("invalid file")
)

func UsageError(err error) {
	slog.Error("invalid usage", "error", err)
	fmt.Fprintln(os.Stderr, Brief)
	os.Exit(2)
}

func ParsePath(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", fmt.Errorf("%w: path is empty", ErrInvalidPath)
	}

	if len(raw) > MaxPathLen {
		return "", fmt.Errorf("%w: path is %d bytes, max is %d", ErrInvalidPath, len(raw), MaxPathLen)
	}

	for _, r := range raw {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("%w: path containts control character %U", ErrInvalidPath, r)
		}
	}

	if os.IsPathSeparator(raw[len(raw)-1]) {
		return "", fmt.Errorf("%w: %q ends with a separator, expected a file name", ErrInvalidPath, raw)
	}

	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", fmt.Errorf("resolve absolute path of %q: %w", raw, err)
	}
	if len(abs) > MaxPathLen {
		return "", fmt.Errorf("%w: absolute path is %d bytes, max is %d", ErrInvalidPath, len(abs), MaxPathLen)
	}

	if info, err := os.Stat(abs); err == nil && info.IsDir() {
		return "", fmt.Errorf("%w: %q is a directory, expected a file", ErrInvalidPath, abs)
	}

	return abs, nil
}
