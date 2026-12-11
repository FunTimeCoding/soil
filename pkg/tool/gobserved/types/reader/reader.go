package reader

import (
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
)

type Reader struct {
	User     *user.User
	Selector *selector.Selector
}
