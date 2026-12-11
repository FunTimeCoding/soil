package usage

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"

func New(
	instance string,
	u *user.User,
	panel string,
	query string,
) *Usage {
	return &Usage{Instance: instance, User: u, Panel: panel, Query: query}
}
