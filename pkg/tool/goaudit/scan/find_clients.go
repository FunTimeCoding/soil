package scan

import (
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/matrix"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func findClients(
	v fs.FS,
	root string,
	current string,
	repo string,
	configuration *audit_configuration.Configuration,
) []*matrix.Client {
	var result []*matrix.Client
	file := filepath.Join(current, "client.go")

	if vfs.Exists(v, file) &&
		!source.IsGeneratedHeader(vfs.ReadString(v, file)) &&
		!isExcluded(root, current, configuration) {
		c := scanClient(v, root, current, repo)
		result = append(result, c)

		return result
	}

	for _, n := range vfs.MustNames(v, current) {
		if isExcludedDirectory(n) {
			continue
		}

		c := filepath.Join(current, n)

		if !vfs.DirectoryExists(v, c) {
			continue
		}

		result = append(result, findClients(v, root, c, repo, configuration)...)
	}

	return result
}
