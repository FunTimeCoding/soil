package scan

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

func Services(
	v fs.FS,
	repo string,
	configuration *audit_configuration.Configuration,
) []*Service {
	var result []*Service
	toolDirectory := "pkg/tool"

	if !vfs.DirectoryExists(v, toolDirectory) {
		return nil
	}

	for _, name := range vfs.MustNames(v, toolDirectory) {
		if !strings.HasPrefix(name, soil.Go) {
			continue
		}

		if !vfs.DirectoryExists(v, filepath.Join(toolDirectory, name)) {
			continue
		}

		s := scanService(
			v,
			filepath.Join(toolDirectory, name),
			name,
			repo,
			configuration,
		)

		if s != nil {
			result = append(result, s)
		}
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			return result[i].Name < result[j].Name
		},
	)

	return result
}
