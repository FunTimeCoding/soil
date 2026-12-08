package index

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"golang.org/x/tools/go/packages"
)

func (s *Snapshot) loadExternals(
	paths []string,
	syntax bool,
) {
	mode := packages.NeedName | packages.NeedImports | packages.NeedDeps

	if !syntax {
		mode |= packages.NeedTypes
	}

	o := option.New(s.root, s.graph.Tags)
	o.Tests = false
	o.Mode = mode
	closure, _, e := resolve.Load(o, paths...)
	errors.PanicOnError(e)
	packages.Visit(
		closure,
		nil,
		func(p *packages.Package) {
			if _, workspace := s.graph.Nodes[p.PkgPath]; workspace {
				return
			}

			s.storeImports(p)

			if !syntax && p.Types != nil {
				s.storeExternal(p.Types)
			}
		},
	)

	if !syntax {
		return
	}

	o.Mode = packages.LoadSyntax
	loaded, _, e := resolve.Load(o, paths...)
	errors.PanicOnError(e)

	for _, p := range loaded {
		if p.Types == nil {
			continue
		}

		s.storeExternal(p.Types)

		if p.TypesInfo != nil {
			s.storeSyntaxExternal(p)
		}
	}
}
