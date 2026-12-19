package changed

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
)

func NewHook(
	x context.Context,
	directory string,
	hook string,
) *Range {
	switch hook {
	case constant.HookPrePush:
		return NewPush(x, directory)
	case constant.HookPreCommit:
		return NewStaged()
	default:
		return NewAll()
	}
}
