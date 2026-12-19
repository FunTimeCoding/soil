package changed

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
)

func NewPush(
	x context.Context,
	directory string,
) *Range {
	base := Upstream(x, directory)

	if base == "" {
		return NewAll()
	}

	return New(base, constant.HeadReference)
}
