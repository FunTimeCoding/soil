package extended

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
)

func Piggyback(value string) gomponents.Node {
	return gomponents.Attr(constant.ExtendedPiggyback, value)
}
