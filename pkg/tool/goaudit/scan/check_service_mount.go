package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkServiceMount(
	v fs.FS,
	path string,
) {
	if !s.guarded() {
		return
	}

	owner := path

	if daemon := filepath.Join(
		path,
		constant.DaemonDirectory,
	); vfs.DirectoryExists(
		v,
		daemon,
	) {
		owner = daemon
	}

	if !vfs.Exists(v, filepath.Join(owner, constant.MountFileName)) {
		s.addConcern(
			constant.MissingServiceMountKey,
			constant.MissingServiceMountText,
			path,
		)
	}
}
