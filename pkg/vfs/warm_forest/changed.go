package warm_forest

import "slices"

func (f *Forest) Changed(since uint64) (map[string][]string, uint64) {
	f.lock.Lock()
	defer f.lock.Unlock()
	result := make(map[string][]string, len(f.changed))

	for root, paths := range f.changed {
		for p, generation := range paths {
			if generation > since {
				result[root] = append(result[root], p)
			}
		}
	}

	for root := range result {
		slices.Sort(result[root])
	}

	return result, f.generation
}
