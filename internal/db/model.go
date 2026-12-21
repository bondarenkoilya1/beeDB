package db

import "os"

type Database struct {
	File          *os.File
	RelationNames map[string]struct{}
}
