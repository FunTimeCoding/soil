package index

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/source/index/record"
	"github.com/funtimecoding/soil/pkg/source/index/xref"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"slices"
)

func (s *Snapshot) refreshReferences() map[string]*record.References {
	g := s.graph
	result := make(map[string]*record.References, len(g.Units))
	keys := make(map[string]string)
	var directories []string

	for path, u := range g.Units {
		k := unitDigest(
			g,
			u,
			s.fileHash(u.Files),
			s.fingerprints,
			constant.IndexReferencesKind,
		)
		r, found := s.fetch(
			constant.IndexReferencesKind,
			path,
			k,
			record.NewReferences(),
		)

		if found {
			result[path] = r.(*record.References)

			continue
		}

		keys[path] = k
		directories = append(directories, u.Directory)
	}

	if len(keys) == 0 {
		return result
	}

	o := option.New(s.root, s.graph.Tags)
	o.TestVariants = true
	loaded, _, e := resolve.Load(
		o,
		slices.Compact(slices.Sorted(slices.Values(directories)))...,
	)
	errors.PanicOnError(e)
	workspace := make(map[string]bool, len(g.Nodes))

	for path := range g.Nodes {
		workspace[path] = true
	}

	for _, p := range loaded {
		k, wanted := keys[p.PkgPath]

		if !wanted || len(p.Errors) > 0 || p.TypesInfo == nil {
			continue
		}

		r := xref.Extract(p, workspace)
		s.keep(constant.IndexReferencesKind, p.PkgPath, k, r)
		result[p.PkgPath] = r
	}

	return result
}
