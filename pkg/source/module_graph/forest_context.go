package module_graph

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"go/build"
	"io"
	"io/fs"
	"os"
)

func forestContext(f *warm_forest.Forest) build.Context {
	result := build.Default
	result.ReadDir = func(directory string) ([]fs.FileInfo, error) {
		if t, relative, found := f.FindTree(directory); found {
			entries, e := t.ReadDir(relative)

			if e != nil {
				return nil, e
			}

			result := make([]fs.FileInfo, 0, len(entries))

			for _, entry := range entries {
				stat, f := entry.Info()

				if f != nil {
					return nil, f
				}

				result = append(result, stat)
			}

			return result, nil
		}

		return diskDirectory(directory)
	}
	result.OpenFile = func(p string) (io.ReadCloser, error) {
		t, relative, found := f.FindTree(p)

		if !found {
			return os.Open(p)
		}

		b, e := t.ReadFile(relative)

		if e != nil {
			return nil, e
		}

		return io.NopCloser(bytes.NewReader(b)), nil
	}
	result.IsDir = func(p string) bool {
		if t, relative, found := f.FindTree(p); found {
			e, known := t.Entry(relative)

			return known && e.Directory
		}

		return system.DirectoryExists(p)
	}

	return result
}
