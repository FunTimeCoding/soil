package git

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
)

func Push(
	x context.Context,
	directory string,
) {
	Run(x, directory, constant.Push, constant.OriginRemote, constant.Tags)
}
