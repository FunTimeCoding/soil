package index

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"path"
)

func (s *Snapshot) marksStore(name string) string {
	return path.Join(
		constant.IndexBuildDirectory,
		buildName(s.build),
		constant.IndexMarksKind,
		name,
	)
}
