package log

import (
	"github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/strings/split/key_value"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"path/filepath"
	"time"
)

func nameTime(fileName string) time.Time {
	base := filepath.Base(fileName)
	date, _ := key_value.Dot(base)

	return soilTime.Parse(constant.LogTimeLayout, date)
}
