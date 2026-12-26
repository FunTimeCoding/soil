package goreplace

import (
	"github.com/funtimecoding/soil/pkg/tool/goreplace/file_edit"
	"io"
)

func Run(
	path string,
	input string,
	dryRun bool,
	out io.Writer,
) error {
	return applyEdits(
		[]*file_edit.Edit{file_edit.New(path, input)},
		dryRun,
		out,
	)
}
