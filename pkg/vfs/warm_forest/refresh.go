package warm_forest

import "maps"

func (f *Forest) Refresh() map[string][]string {
	f.refreshing.Lock()
	defer f.refreshing.Unlock()
	f.lock.Lock()
	trees := maps.Clone(f.trees)
	f.lock.Unlock()
	result := make(map[string][]string, len(trees))

	for root, t := range trees {
		result[root] = t.Refresh()
	}

	f.record(result)

	return result
}
