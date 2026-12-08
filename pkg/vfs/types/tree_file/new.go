package tree_file

import (
	"bytes"
	"io/fs"
)

func New(
	name string,
	stat fs.FileInfo,
	content []byte,
	entries []fs.DirEntry,
) *File {
	result := &File{name: name, stat: stat, entries: entries}

	if !stat.IsDir() {
		result.content = bytes.NewReader(content)
	}

	return result
}
