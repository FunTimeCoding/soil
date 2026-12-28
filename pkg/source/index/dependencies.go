package index

func (s *Snapshot) Dependencies(path string) (map[string]bool, bool) {
	s.lock.Lock()
	defer s.lock.Unlock()
	result := map[string]bool{}
	complete := true
	queue := []string{path}

	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		imports, found := s.imports(p)

		if !found && p != path {
			complete = false
		}

		for _, i := range imports {
			if !result[i] {
				result[i] = true
				queue = append(queue, i)
			}
		}
	}

	return result, complete
}
