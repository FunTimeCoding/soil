package playbook_text

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"strings"
)

func banner(text string) string {
	stars := max(constant.ViewWidth-len(text)-1, constant.ViewStarLeast)

	return join.Space(text, strings.Repeat(constant.ViewStar, stars))
}
