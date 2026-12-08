package index

import "github.com/funtimecoding/soil/pkg/source/constant"

func (s *Snapshot) refresh() {
	g := s.graph
	s.fingerprints = make(map[string]string, len(g.Nodes))
	s.basis = make(map[string]string, len(g.Nodes))
	s.facts = make(map[string]map[string]any, len(s.kinds))
	s.digests = make(map[string]map[string][]byte, len(s.kinds))

	for _, k := range s.kinds {
		s.facts[k.Name] = make(map[string]any, len(g.Nodes))
	}

	done := make(map[string]bool, len(g.Nodes))
	failed := make(map[string]bool)
	files := make(map[string]string, len(g.Nodes))

	for path, n := range g.Nodes {
		files[path] = s.fileHash(n.Files)
	}

	for {
		var misses []string

		for _, path := range g.Order {
			if done[path] || failed[path] || !ready(g, path, s.fingerprints) {
				continue
			}

			if s.read(
				path,
				key(g, g.Nodes[path], files[path], s.fingerprints),
			) {
				s.basis[path] = files[path]
				done[path] = true

				continue
			}

			misses = append(misses, path)
		}

		if len(misses) == 0 {
			return
		}

		if len(misses) > constant.IndexBulkThreshold {
			misses = remaining(g, done, failed)
		}

		s.compute(misses, done, failed)
	}
}
