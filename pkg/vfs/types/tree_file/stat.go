package tree_file

import "io/fs"

func (f *File) Stat() (fs.FileInfo, error) {
	return f.stat, nil
}
