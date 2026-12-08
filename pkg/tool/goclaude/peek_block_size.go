package goclaude

func peekBlockSize(lines int) int {
	n := min(max(lines/400, 3), 10)

	return n
}
