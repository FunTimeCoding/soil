package goaudit

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func Roots(
	arguments []string,
	workDirectory string,
) ([]string, error) {
	if len(arguments) == 0 {
		root := system.FindDirectoryUp(workDirectory, gitConstant.Directory)

		if root == "" {
			return nil, validation.New(
				"no repository found above %s, pass a root",
				workDirectory,
			)
		}

		return []string{system.ModuleRoot(workDirectory, root)}, nil
	}

	var result []string

	for _, a := range arguments {
		root := a

		if !filepath.IsAbs(root) {
			root = filepath.Join(workDirectory, root)
		}

		if !system.DirectoryExists(root) {
			return nil, validation.New("root does not exist: %s", a)
		}

		result = append(result, root)
	}

	return result, nil
}
