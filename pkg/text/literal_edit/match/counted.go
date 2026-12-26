package match

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/text/constant"
	"github.com/funtimecoding/soil/pkg/text/literal_edit/block"
	"strings"
)

func counted(
	content string,
	b *block.Block,
) ([]*Match, string) {
	offsets := occurrences(content, b.Search)

	if len(offsets) == 0 {
		return nil, notFound(content, b)
	}

	var lines []string

	for _, o := range offsets {
		lines = append(lines, fmt.Sprint(lineNumber(content, o)))
	}

	if len(offsets) != b.Count {
		return nil, fmt.Sprintf(
			constant.CountMismatch,
			b.Number,
			b.Count,
			len(offsets),
			strings.Join(lines, constant.LineSeparator),
		)
	}

	result := make([]*Match, 0, len(offsets))

	for _, o := range offsets {
		result = append(
			result,
			&Match{
				Block:   b,
				Offset:  o,
				Length:  len(b.Search),
				Line:    lineNumber(content, o),
				Replace: b.Replace,
			},
		)
	}

	return result, ""
}
