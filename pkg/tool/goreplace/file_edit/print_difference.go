package file_edit

import (
	textConstant "github.com/funtimecoding/soil/pkg/text/constant"
	"github.com/funtimecoding/soil/pkg/tool/goreplace/constant"
	"io"
	"strings"
)

func (e *Edit) printDifference(out io.Writer) {
	for _, m := range e.matches {
		write(out, constant.BlockHeader, m.Block.Number, m.Line)
		removed := e.content[m.Offset : m.Offset+m.Length]
		added := m.Replace

		if m.Block.Opening != textConstant.SearchMarker {
			removed = strings.TrimSuffix(removed, "\n")
			added = strings.TrimPrefix(strings.TrimSuffix(added, "\n"), "\n")
		}

		if m.Length > 0 {
			for line := range strings.SplitSeq(removed, "\n") {
				write(out, "%s%s", constant.RemovedPrefix, line)
			}
		}

		if added == "" {
			continue
		}

		for line := range strings.SplitSeq(added, "\n") {
			write(out, "%s%s", constant.AddedPrefix, line)
		}
	}
}
