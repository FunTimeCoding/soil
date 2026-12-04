package mirror

import (
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/go-git/go-git/v5"
)

func (m *Mirror) Revision() string {
	r, e := git.PlainOpen(m.directory)

	if e != nil {
		return ""
	}

	head, f := r.Head()

	if f != nil {
		return ""
	}

	return head.Hash().String()[:constant.HashLength]
}
