package log

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/strings/split/key_value"
	"path/filepath"
	"time"
)

func nameTime(fileName string) time.Time {
	base := filepath.Base(fileName)
	date, _ := key_value.Dot(base)
	result, e := time.ParseInLocation(constant.LogTimeLayout, date, time.Local)
	errors.Panic(e)

	return result
}
