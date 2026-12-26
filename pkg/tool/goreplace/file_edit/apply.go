package file_edit

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/text/literal_edit/match"
	"github.com/funtimecoding/soil/pkg/tool/goreplace/constant"
	"io"
)

func (e *Edit) Apply(
	dryRun bool,
	out io.Writer,
) {
	write(out, constant.FileHeader, e.Path)
	e.printDifference(out)

	if dryRun {
		write(out, constant.DryRunApplied, e.Path, e.blocks(), len(e.matches))

		return
	}

	system.WriteFile(
		e.Path,
		[]byte(match.Apply(e.content, e.matches)),
		system.Mode(e.Path),
	)
	write(out, constant.Applied, e.Path, e.blocks(), len(e.matches))
}
