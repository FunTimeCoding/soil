package git

import "github.com/funtimecoding/soil/pkg/git/constant"

func IsCleanCommand(directory string) bool {
	return Run(directory, constant.Status, constant.Porcelain) == ""
}
