package option

import (
	"github.com/funtimecoding/soil/pkg/errors"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"time"
)

func Day(text string) time.Time {
	if text == "" {
		return time.Time{}
	}

	result, e := time.ParseInLocation(timeConstant.DateYear, text, time.Local)
	errors.Panic(e)

	return result
}
