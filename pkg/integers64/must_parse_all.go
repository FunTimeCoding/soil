package integers64

func MustParseAll(s []string) []int64 {
	result := make([]int64, len(s))

	for i, l := range s {
		result[i] = MustParse(l)
	}

	return result
}
