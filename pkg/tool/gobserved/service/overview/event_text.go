package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"regexp"
	"strconv"
)

func eventText(line string) string {
	m := regexp.MustCompile(constant.EventMessagePattern).FindStringSubmatch(
		line,
	)

	if m == nil {
		return line
	}

	result, e := strconv.Unquote(m[1])

	if e != nil {
		return line
	}

	return result
}
