package index

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/source/index/kind"
	"path"
)

func (s *Snapshot) kindStore(
	base string,
	k *kind.Kind,
) string {
	return path.Join(
		constant.IndexBuildDirectory,
		buildName(s.build),
		base,
		k.Name,
	)
}
