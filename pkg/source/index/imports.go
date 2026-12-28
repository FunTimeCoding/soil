package index

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/source/index/record"
)

func (s *Snapshot) imports(path string) ([]string, bool) {
	if n, workspace := s.graph.Nodes[path]; workspace {
		return n.Imports, true
	}

	r, found := s.fetch(
		constant.IndexImportsKind,
		path,
		externalKey(path, externalVersion(path, s.graph.Requirements)),
		record.NewExternal(nil),
	)

	if !found {
		return nil, false
	}

	return r.(*record.External).Imports, true
}
