package mirror

import (
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5"
)

func (m *Mirror) MergeBase(commit string) (string, error) {
	r, e := git.PlainOpen(m.directory)

	if e != nil {
		return "", e
	}

	c, f := resolve(r, commit)

	if f != nil {
		return "", f
	}

	checkedOut, g := resolve(r, constant.HeadReference)

	if g != nil {
		return "", g
	}

	bases, h := c.MergeBase(checkedOut)

	if h != nil {
		return "", h
	}

	if len(bases) == 0 {
		return "", conflict.Format(constant.UnrelatedFormat, commit)
	}

	return bases[0].Hash.String(), nil
}
