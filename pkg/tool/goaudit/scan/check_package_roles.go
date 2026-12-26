package scan

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"slices"
)

func (s *Service) checkPackageRoles(
	v fs.FS,
	path string,
	configuration *audit_configuration.Configuration,
) {
	kept := configuration.StrayPackage[s.Name]

	for _, name := range vfs.MustNames(v, path) {
		if !vfs.DirectoryExists(v, filepath.Join(path, name)) ||
			slices.Contains(constant.PackageRoles, name) ||
			slices.Contains(kept, name) {
			continue
		}

		s.addConcern(
			constant.StrayPackageKey,
			fmt.Sprintf(constant.StrayPackageText, name),
			path,
		)
	}
}
