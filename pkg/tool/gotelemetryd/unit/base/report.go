package base

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/error_report"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/exception"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/stack_frame"
)

func Report(
	service string,
	value string,
	functions ...string,
) *error_report.Report {
	e := exception.New("alfaError", value)

	for _, name := range functions {
		f := stack_frame.New(
			"example.org/alfa",
			name,
			"/bravo/alfa.go",
			len(value),
		)
		f.Own = true
		e.Frames = append(e.Frames, f)
	}

	result := error_report.New(service, "v1")
	result.Level = "error"
	result.Exceptions = append(result.Exceptions, e)

	return result
}
