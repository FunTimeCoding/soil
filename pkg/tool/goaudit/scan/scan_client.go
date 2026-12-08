package scan

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/matrix"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"strings"
)

func scanClient(
	v fs.FS,
	root string,
	path string,
	repo string,
) *matrix.Client {
	relative := strings.TrimPrefix(path, fmt.Sprintf("%s/", root))
	result := matrix.NewClient()
	result.Path = fmt.Sprintf("pkg/%s", relative)
	result.Repo = repo
	result.Must = hasMustFiles(v, path)
	result.Basic = vfs.DirectoryExists(v, filepath.Join(path, "basic"))
	result.Constant = vfs.DirectoryExists(
		v,
		filepath.Join(path, constant.ConstantDirectory),
	)
	result.Example = vfs.DirectoryExists(v, filepath.Join(path, "example"))
	result.Entity = hasEntityPackages(v, path)

	return result
}
