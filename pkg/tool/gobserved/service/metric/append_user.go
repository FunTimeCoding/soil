package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
	"slices"
)

func appendUser(
	v []*user.User,
	u *user.User,
) []*user.User {
	if slices.ContainsFunc(v, u.Same) {
		return v
	}

	return append(v, u)
}
