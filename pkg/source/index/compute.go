package index

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/source/constant"
	"github.com/funtimecoding/soil/pkg/source/index/record"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"golang.org/x/tools/go/packages"
)

func (s *Snapshot) compute(
	paths []string,
	done map[string]bool,
	failed map[string]bool,
) {
	g := s.graph
	o := option.New(s.root, s.graph.Tags)
	o.Tests = false
	o.Source = load_source.New(nil)
	loaded, _, e := resolve.Load(o, paths...)
	errors.PanicOnError(e)
	pathPackages := make(map[string]*packages.Package, len(loaded))

	for _, p := range loaded {
		pathPackages[p.PkgPath] = p
	}

	for _, path := range g.Order {
		if done[path] || failed[path] {
			continue
		}

		p, wanted := pathPackages[path]

		if !wanted {
			continue
		}

		if len(p.Errors) > 0 || p.Types == nil || !ready(
			g,
			path,
			s.fingerprints,
		) {
			failed[path] = true

			continue
		}

		parsed := s.parsedHash(o.Source, g.Nodes[path].Files)
		k := key(g, g.Nodes[path], parsed, s.fingerprints)
		persist := !s.importsMoved(path)
		fingerprint := Fingerprint(p, s.fingerprints)

		if persist {
			s.keep(
				constant.IndexPackageKind,
				path,
				k,
				record.NewPackage(fingerprint),
			)
		}

		s.fingerprints[path] = fingerprint
		s.basis[path] = parsed

		for _, kind := range s.kinds {
			if _, known := s.facts[kind.Name][path]; known {
				continue
			}

			v := kind.Extract(p)

			if persist {
				s.keep(
					s.kindStore(constant.IndexFactsKind, kind),
					path,
					s.kindKey(k, kind),
					v,
				)
			}

			s.facts[kind.Name][path] = v
		}

		done[path] = true
	}

	for _, path := range paths {
		if !done[path] {
			failed[path] = true
		}
	}
}
