package reader

import (
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
)

func New(
	u *user.User,
	s *selector.Selector,
) *Reader {
	return &Reader{User: u, Selector: s}
}
