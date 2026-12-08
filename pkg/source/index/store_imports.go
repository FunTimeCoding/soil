package index

import (
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/source/index/record"
	"golang.org/x/tools/go/packages"
	"maps"
	"slices"
)

func (s *Snapshot) storeImports(p *packages.Package) {
	k := externalKey(
		p.PkgPath,
		externalVersion(p.PkgPath, s.graph.Requirements),
	)

	if s.holds(constant.IndexImportsKind, p.PkgPath, k) {
		return
	}

	s.keep(
		constant.IndexImportsKind,
		p.PkgPath,
		k,
		record.NewExternal(slices.Sorted(maps.Keys(p.Imports))),
	)
}
