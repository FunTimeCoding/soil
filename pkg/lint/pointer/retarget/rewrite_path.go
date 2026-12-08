package retarget

import (
	"github.com/funtimecoding/soil/pkg/lint/types/path_move"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"path"
	"path/filepath"
	"strings"
)

func rewritePath(
	moves []*path_move.Move,
	source string,
	normalized string,
	target string,
) string {
	moved, found := apply(moves, target)

	if !found {
		return ""
	}

	result := moved

	if before, okay := strings.CutSuffix(target, normalized); okay {
		implicit := before

		if implicit != "" {
			head, _ := apply(
				moves,
				strings.TrimSuffix(implicit, stringsConstant.Slash),
			)
			prefix := join.Empty(head, stringsConstant.Slash)

			if after, okay := strings.CutPrefix(moved, prefix); okay {
				result = after
			}
		}
	} else if relative, e := filepath.Rel(path.Dir(source), moved); e == nil {
		result = filepath.ToSlash(relative)
	}

	if result == normalized {
		return ""
	}

	return result
}
