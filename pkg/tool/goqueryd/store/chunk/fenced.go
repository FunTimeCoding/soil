package chunk

func fenced(
	position int,
	fences []CodeFence,
) bool {
	for _, f := range fences {
		if position > f.start && position < f.end {
			return true
		}
	}

	return false
}
