package integers

func MustParseAll(s []string) []int {
	result := make([]int, len(s))

	for i, l := range s {
		result[i] = MustParse(l)
	}

	return result
}
