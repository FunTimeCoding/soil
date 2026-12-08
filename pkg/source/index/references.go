package index

import "github.com/funtimecoding/soil/pkg/source/index/xref"

func (s *Snapshot) References() *xref.Index {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.references != nil {
		return s.references
	}

	s.ensure()
	directories := make(map[string]string, len(s.graph.Units))

	for path, u := range s.graph.Units {
		directories[path] = u.Directory
	}

	s.references = xref.New(s.refreshReferences(), directories)

	return s.references
}
