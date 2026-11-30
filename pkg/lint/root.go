package lint

import (
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func Root(
	flag string,
	workDirectory string,
) (string, string, error) {
	if flag != "" {
		root := flag

		if !filepath.IsAbs(root) {
			root = filepath.Join(workDirectory, root)
		}

		return root, root, nil
	}

	repository := system.FindDirectoryUp(workDirectory, gitConstant.Directory)

	if repository == "" {
		return "", "", validation.New(
			"no repository found above %s, pass --%s",
			workDirectory,
			argumentConstant.Root,
		)
	}

	return system.ModuleRoot(workDirectory, repository), workDirectory, nil
}
