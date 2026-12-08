package warm_forest

func (f *Forest) record(changes map[string][]string) {
	f.lock.Lock()
	defer f.lock.Unlock()
	advanced := false

	for root, paths := range changes {
		if len(paths) == 0 {
			continue
		}

		if !advanced {
			f.generation++
			advanced = true
		}

		if f.changed[root] == nil {
			f.changed[root] = make(map[string]uint64)
		}

		for _, p := range paths {
			f.changed[root][p] = f.generation
		}
	}
}
