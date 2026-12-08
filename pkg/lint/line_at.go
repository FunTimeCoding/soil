package lint

func lineAt(
	lines []string,
	index int,
) string {
	if index < len(lines) {
		return lines[index]
	}

	return ""
}
