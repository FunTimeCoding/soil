package screen

func blank(columns int) []rune {
	result := make([]rune, columns)

	for i := range result {
		result[i] = ' '
	}

	return result
}
