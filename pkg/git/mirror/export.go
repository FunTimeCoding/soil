package mirror

import (
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func (m *Mirror) Export(
	commit string,
	target string,
) (string, error) {
	r, e := git.PlainOpen(m.directory)

	if e != nil {
		return "", e
	}

	c, f := resolve(r, commit)

	if f != nil {
		return "", f
	}

	tree, g := c.Tree()

	if g != nil {
		return "", g
	}

	h := tree.Files().ForEach(
		func(o *object.File) error { return write(target, o) },
	)

	return c.Hash.String()[:constant.HashLength], h
}
