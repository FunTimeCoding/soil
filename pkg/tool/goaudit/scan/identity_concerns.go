package scan

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func IdentityConcerns(
	v fs.FS,
	path string,
	name string,
) []*concern.Concern {
	file := filepath.Join(
		path,
		constant.ConstantDirectory,
		constant.ConstantFileName,
	)

	if !vfs.Exists(v, file) {
		return []*concern.Concern{
			concern.NewPackage(
				constant.IdentityMissingFileKey,
				constant.IdentityMissingFileText,
				path,
			),
		}
	}

	return checkIdentitySource(vfs.ReadString(v, file), file, path, name)
}
