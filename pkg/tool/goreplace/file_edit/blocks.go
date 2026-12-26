package file_edit

func (e *Edit) blocks() int {
	seen := map[int]bool{}

	for _, m := range e.matches {
		seen[m.Block.Number] = true
	}

	return len(seen)
}
