package lint

func lineOrEmpty(
	lines []string,
	index int,
) string {
	if index < len(lines) {
		return lines[index]
	}

	return ""
}
