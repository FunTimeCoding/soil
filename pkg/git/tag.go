package git

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
)

func Tag(
	x context.Context,
	directory string,
	name string,
) {
	Run(x, directory, constant.Tag, name)
}
