package storage

import (
	shared "beeDB"
	"math"
)

type PageType = uint32

const (
	HeaderSize                      = 512
	PageSize                        = 4 * 1024
	PageHeaderSize                  = 8
	PayloadSize                     = PageSize - PageHeaderSize
	InvalidPageNumber shared.PageID = math.MaxUint32
)
const (
	PageData = iota
	PageCatalog
)
