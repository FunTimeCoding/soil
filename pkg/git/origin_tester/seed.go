package origin_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"io/fs"
	"os"
	"path/filepath"
)

func (o *Origin) Seed(source string) string {
	o.t.Helper()
	assert.FatalOnError(
		o.t,
		filepath.WalkDir(
			source,
			func(path string, d fs.DirEntry, e error) error {
				if e != nil || d.IsDir() {
					return e
				}

				relative, f := filepath.Rel(source, path)

				if f != nil {
					return f
				}

				b, g := os.ReadFile(path)

				if g != nil {
					return g
				}

				target := filepath.Join(o.Directory, relative)

				if h := os.MkdirAll(filepath.Dir(target), 0o700); h != nil {
					return h
				}

				return os.WriteFile(target, b, 0o600)
			},
		),
	)

	return o.commitAll(source)
}
