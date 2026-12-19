package git

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
)

func IsCleanCommand(
	x context.Context,
	directory string,
) bool {
	return Run(x, directory, constant.Status, constant.Porcelain) == ""
}
