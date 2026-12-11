package metric_convert

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
)

func userLabel(u *user.User) string {
	if u.Instance == "" {
		return join.Space(u.Kind, u.Name)
	}

	return join.Space(u.Kind, join.Slash([]string{u.Instance, u.Name}))
}
