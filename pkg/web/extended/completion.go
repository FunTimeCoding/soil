package extended

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
)

func Completion(script string) gomponents.Node {
	return gomponents.Attr(constant.ExtendedCompletion, script)
}
