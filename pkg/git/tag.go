package git

import "github.com/funtimecoding/soil/pkg/git/constant"

func Tag(
	directory string,
	name string,
) {
	Run(directory, constant.Tag, name)
}
