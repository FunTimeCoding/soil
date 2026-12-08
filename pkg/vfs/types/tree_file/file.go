package tree_file

import (
	"bytes"
	"io/fs"
)

type File struct {
	name    string
	stat    fs.FileInfo
	content *bytes.Reader
	entries []fs.DirEntry
	offset  int
}
