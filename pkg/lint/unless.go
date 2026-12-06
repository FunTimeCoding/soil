package lint

import (
	"github.com/funtimecoding/soil/pkg/lint/file_report"
	"io"
)

func Unless(
	skipped func(string) bool,
	c Checker,
) Checker {
	return func(
		path string,
		r io.Reader,
	) *file_report.Report {
		if skipped(path) {
			return file_report.New(path, r).Finalize()
		}

		return c(path, r)
	}
}
