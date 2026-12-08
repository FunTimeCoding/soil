package layer

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func (l *Layer) ReadDirectory(path string) ([]fs.DirEntry, error) {
	stat, e := l.Stat(path)

	if e != nil {
		return nil, e
	}

	if !stat.IsDir() {
		return nil, fs.ErrInvalid
	}

	names := map[string]bool{}

	if !l.movedAway(path) {
		if t, relative, found := l.trees.FindTree(path); found {
			for _, name := range t.Children(relative) {
				names[name] = true
			}
		} else if entries, f := os.ReadDir(path); f == nil {
			for _, entry := range entries {
				names[entry.Name()] = true
			}
		}
	}

	for p := range l.writtenPaths() {
		if beneath(path, p) {
			relative, f := filepath.Rel(path, p)

			if f == nil {
				names[strings.SplitN(relative, string(filepath.Separator), 2)[0]] = true
			}
		}
	}

	var result []fs.DirEntry

	for _, name := range slices.Sorted(maps.Keys(names)) {
		if child, f := l.Stat(filepath.Join(path, name)); f == nil {
			result = append(result, fs.FileInfoToDirEntry(child))
		}
	}

	return result, nil
}
