package sentry_envelope

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/stack_frame"
	"strings"
)

func dropReporter(frames []*stack_frame.Frame) []*stack_frame.Frame {
	for i, f := range frames {
		if !strings.HasPrefix(f.Module, constant.ReporterModule) {
			return frames[i:]
		}
	}

	return frames
}
