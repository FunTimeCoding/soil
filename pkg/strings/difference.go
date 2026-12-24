package strings

func Difference(
	v []string,
	excluded []string,
) []string {
	var result []string

	for i, value := range v {
		keep := true

		for _, remove := range excluded {
			if value == remove {
				keep = false
			}
		}

		if keep {
			result = append(result, v[i])
		}
	}

	return result
}
