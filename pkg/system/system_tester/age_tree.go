package system_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

func (o *Tester) AgeTree(
	directory string,
	touched time.Time,
) {
	o.t.Helper()
	assert.FatalOnError(
		o.t,
		filepath.WalkDir(
			directory,
			func(path string, _ fs.DirEntry, e error) error {
				if e != nil {
					return e
				}

				return os.Chtimes(path, touched, touched)
			},
		),
	)
}
