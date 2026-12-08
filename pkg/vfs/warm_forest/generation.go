package warm_forest

func (f *Forest) Generation(roots ...string) uint64 {
	for _, root := range roots {
		f.Tree(root)
	}

	f.lock.Lock()
	defer f.lock.Unlock()

	return f.generation
}
