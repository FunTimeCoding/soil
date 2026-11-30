package git

import "github.com/funtimecoding/soil/pkg/git/constant"

func Push(directory string) {
	Run(directory, constant.Push, constant.OriginRemote, constant.Tags)
}
