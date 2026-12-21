package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/holder_list"
	"time"
)

func New() *Lite {
	return &Lite{Connect: Connect, Holders: holder_list.New(), Clock: time.Now}
}
