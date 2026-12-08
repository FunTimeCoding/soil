package index

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"golang.org/x/tools/go/packages"
)

func (s *Snapshot) storeSyntaxExternal(p *packages.Package) {
	path := p.Types.Path()
	k := externalKey(path, externalVersion(path, s.graph.Requirements))

	for _, kind := range s.kinds {
		if kind.ExternalSyntax == nil {
			continue
		}

		target := s.kindStore(constant.IndexExternalKind, kind)

		if kk := s.kindKey(k, kind); !s.holds(target, path, kk) {
			s.keep(target, path, kk, kind.ExternalSyntax(p))
		}
	}
}
