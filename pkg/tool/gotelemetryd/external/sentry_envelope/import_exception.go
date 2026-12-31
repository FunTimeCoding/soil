package sentry_envelope

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/exception"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/stack_frame"
	"github.com/getsentry/sentry-go"
	"slices"
)

func importException(v *sentry.Exception) *exception.Exception {
	result := exception.New(v.Type, v.Value)

	if v.Stacktrace == nil {
		return result
	}

	for _, f := range slices.Backward(v.Stacktrace.Frames) {
		imported := stack_frame.New(f.Module, f.Function, f.AbsPath, f.Lineno)
		imported.Own = f.InApp
		result.Frames = append(result.Frames, imported)
	}

	result.Frames = dropReporter(result.Frames)

	return result
}
