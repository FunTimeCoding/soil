package time

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"strconv"
	"time"
)

func MustParseUnixNano(nsStr string) time.Time {
	result, e := strconv.ParseInt(nsStr, 10, 64)
	errors.Panic(e)

	return time.Unix(0, result)
}
