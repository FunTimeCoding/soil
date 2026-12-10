package metric

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"

type Metric struct {
	Name  string
	Type  string
	Help  string
	Users []*user.User
}
