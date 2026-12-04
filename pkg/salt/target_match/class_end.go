package target_match

func classEnd(
	runes []rune,
	start int,
) int {
	j := start + 1

	if j < len(runes) && runes[j] == '!' {
		j++
	}

	if j < len(runes) && runes[j] == ']' {
		j++
	}

	for ; j < len(runes); j++ {
		if runes[j] == ']' {
			return j
		}
	}

	return -1
}
