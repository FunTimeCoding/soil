package markup_outline

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/line"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
	"strings"
)

func entryTree(lines []*line.Line) []*outline_entry.Entry {
	var roots []*outline_entry.Entry
	var open []*outline_entry.Entry
	scalar := -1

	for _, l := range lines {
		content := strings.TrimSpace(withoutComment(l.Text))
		indent := indentation(l.Text)

		if content == "" {
			continue
		}

		if scalar >= 0 {
			if indent > scalar {
				continue
			}

			scalar = -1
		}

		e := outline_entry.New(content, indent, l.Number, l.Guards)

		if constant.BlockScalar.MatchString(content) {
			scalar = indent
		}

		for len(open) > 0 && !encloses(open[len(open)-1], e) {
			open = open[:len(open)-1]
		}

		if len(open) == 0 {
			roots = append(roots, e)
		} else {
			parent := open[len(open)-1]
			parent.Children = append(parent.Children, e)
		}

		open = append(open, e)
	}

	return roots
}
