package db

import "os"

type Database struct {
	File       *os.File
	TableNames map[string]struct{}
}
