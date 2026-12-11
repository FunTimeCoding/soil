package usage

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"

type Usage struct {
	Instance string
	User     *user.User
	Panel    string
	Query    string
}
