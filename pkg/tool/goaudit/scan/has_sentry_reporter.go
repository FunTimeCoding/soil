package scan

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/parse"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"strings"
)

func hasSentryReporter(
	v fs.FS,
	directory string,
) bool {
	for _, name := range vfs.MustNames(v, directory) {
		if !strings.HasSuffix(name, soil.GoExtension) {
			continue
		}

		f, _, e := parse.Source(
			name,
			vfs.ReadString(v, filepath.Join(directory, name)),
		)

		if e != nil {
			continue
		}

		for _, name := range []string{"New", "NewOptional"} {
			if parse.HasCall(
				f,
				"github.com/funtimecoding/soil/pkg/errors/sentry/reporter",
				name,
			) {
				return true
			}
		}

		for _, name := range []string{
			"New",
			"NewCommandLine",
			"NewOptionalCommandLine",
		} {
			if parse.HasCall(
				f,
				"github.com/funtimecoding/soil/pkg/instrument",
				name,
			) {
				return true
			}
		}
	}

	return false
}
