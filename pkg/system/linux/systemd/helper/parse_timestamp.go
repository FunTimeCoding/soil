package helper

import (
	"github.com/funtimecoding/soil/pkg/system/constant"
	"strconv"
	"strings"
	"time"
)

func ParseTimestamp(s string) time.Time {
	if seconds, okay := strings.CutPrefix(s, constant.SystemdUnixPrefix); okay {
		result, e := strconv.ParseInt(seconds, 10, 64)

		if e != nil {
			return time.Time{}
		}

		return time.Unix(result, 0).UTC()
	}

	result, e := time.Parse(constant.SystemdDateTime, s)

	if e != nil {
		return time.Time{}
	}

	return result
}
