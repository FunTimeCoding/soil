package concern_tracker

func (t *Tracker) Loaded() bool {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	for _, k := range t.kinds {
		for _, s := range k.Sources {
			if !k.Loaded[s] {
				return false
			}
		}
	}

	return true
}
