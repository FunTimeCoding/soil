package goreplace

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goreplace/constant"
	"github.com/funtimecoding/soil/pkg/tool/goreplace/file_edit"
	"io"
	"strings"
)

func applyEdits(
	edits []*file_edit.Edit,
	dryRun bool,
	out io.Writer,
) error {
	var failed []string

	for _, v := range edits {
		if failures := v.Locate(); len(failures) > 0 {
			failed = append(
				failed,
				fmt.Sprintf(
					constant.FileFailed,
					v.Path,
					strings.Join(failures, "\n"),
				),
			)
		}
	}

	if len(failed) > 0 {
		return fmt.Errorf(constant.Failed, strings.Join(failed, "\n"))
	}

	for _, v := range edits {
		v.Apply(dryRun, out)
	}

	return nil
}
