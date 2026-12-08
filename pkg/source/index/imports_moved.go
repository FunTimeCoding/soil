package index

func (s *Snapshot) importsMoved(path string) bool {
	for _, i := range s.graph.Nodes[path].Imports {
		n, workspace := s.graph.Nodes[i]

		if !workspace {
			continue
		}

		if s.fileHash(n.Files) != s.basis[i] {
			return true
		}
	}

	return false
}
