package memory_reference

import (
	"github.com/funtimecoding/soil/pkg/lint/pointer"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"strings"
)

func spanPaths(
	span string,
	bases []string,
) []string {
	if strings.Contains(span, constant.LocatorSeparator) {
		return nil
	}

	bare := len(bases) > 0 && pointer.IsBareName(span)

	if !bare && !pointer.IsPath(span) {
		return nil
	}

	var result []string

	for _, c := range pointer.Expand(pointer.NewSpan(span)) {
		if !bare {
			result = append(result, pointer.Normalize(c.Span))

			continue
		}

		for _, base := range bases {
			result = append(
				result,
				pointer.Normalize(
					join.Empty(base, stringsConstant.Slash, c.Span),
				),
			)
		}
	}

	return result
}
