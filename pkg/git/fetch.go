package git

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
)

func Fetch(
	x context.Context,
	directory string,
) {
	Run(x, directory, constant.Fetch, constant.Prune, constant.PruneTags)
}
