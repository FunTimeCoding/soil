package goclaude

func peekContextDepth(lines int) int {
	m := min(max(lines/1500, 1), 3)

	return m
}
