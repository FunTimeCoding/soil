package caller_count

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"slices"
	"strings"
)

func callerKind(
	path string,
	home string,
	file string,
) string {
	segments := strings.Split(path, "/")

	switch {
	case strings.HasSuffix(file, soil.TestSuffix):
		return constant.CallerTest
	case path == home:
		return constant.CallerInternal
	case slices.ContainsFunc(segments, source.IsTestHome):
		return constant.CallerSupport
	}

	return constant.CallerProduction
}
