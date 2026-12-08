package scan

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"strings"
)

func hasReporterField(
	v fs.FS,
	serverPath string,
) bool {
	for _, name := range vfs.MustNames(v, serverPath) {
		if !strings.HasSuffix(name, soil.GoExtension) {
			continue
		}

		content := vfs.ReadString(v, filepath.Join(serverPath, name))

		if strings.Contains(content, "reporter") {
			return true
		}
	}

	return false
}
