package scan

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"sort"
	"strings"
)

func MisplacedTests(v fs.FS) []*concern.Concern {
	var result []*concern.Concern

	for _, path := range vfs.Files(v) {
		if !strings.HasSuffix(path, soil.TestSuffix) {
			continue
		}

		if isTestHomePath(path) {
			continue
		}

		result = append(
			result,
			concern.NewFile(
				constant.MisplacedTestKey,
				constant.MisplacedTestText,
				path,
				false,
			),
		)
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			return result[i].Path < result[j].Path
		},
	)

	return result
}
