package index

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"go/types"
)

func (s *Snapshot) storeExternal(p *types.Package) {
	path := p.Path()
	k := externalKey(path, externalVersion(path, s.graph.Requirements))

	for _, kind := range s.kinds {
		if kind.External == nil {
			continue
		}

		target := s.kindStore(constant.IndexExternalKind, kind)

		if kk := s.kindKey(k, kind); !s.holds(target, path, kk) {
			s.keep(target, path, kk, kind.External(p))
		}
	}
}
