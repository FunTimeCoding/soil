package scan

import (
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/system/virtual_file_system"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/matrix"
	"path/filepath"
)

func findClients(
	v *virtual_file_system.System,
	root string,
	current string,
	repo string,
	configuration *audit_configuration.Configuration,
) []*matrix.Client {
	var result []*matrix.Client
	file := filepath.Join(current, "client.go")

	if v.Has(file) &&
		!source.IsGeneratedHeader(v.ReadString(file)) &&
		!isExcluded(root, current, configuration) {
		c := scanClient(v, root, current, repo)
		result = append(result, c)

		return result
	}

	for _, n := range v.MustReadDirectory(current) {
		if isExcludedDirectory(n) {
			continue
		}

		c := filepath.Join(current, n)

		if !v.DirectoryExists(c) {
			continue
		}

		result = append(result, findClients(v, root, c, repo, configuration)...)
	}

	return result
}
