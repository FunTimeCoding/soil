package web

import (
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"time"
)

func formWindow(
	start string,
	end string,
) *window.Window {
	result := window.Whole()

	if t, e := time.Parse(constant.FilterFormat, start); start != "" && e == nil {
		result.WithStart(t)
	}

	if t, e := time.Parse(constant.FilterFormat, end); end != "" && e == nil {
		result.WithEnd(t)
	}

	return result
}
