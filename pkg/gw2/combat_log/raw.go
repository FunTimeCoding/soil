package combat_log

import (
	"github.com/funtimecoding/soil/pkg/gw2/constant"
	"time"
)

func Raw(name string) bool {
	_, e := time.Parse(constant.LogTimeLayout, name)

	return e == nil
}
