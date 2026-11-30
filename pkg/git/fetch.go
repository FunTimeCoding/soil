package git

import "github.com/funtimecoding/soil/pkg/git/constant"

func Fetch(directory string) {
	Run(directory, constant.Fetch, constant.Prune, constant.PruneTags)
}
