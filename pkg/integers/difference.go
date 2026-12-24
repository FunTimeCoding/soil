package integers

func Difference(
	v []int,
	excluded []int,
) []int {
	var result []int

	for i, a := range v {
		keep := true

		for _, remove := range excluded {
			if a == remove {
				keep = false
			}
		}

		if keep {
			result = append(result, v[i])
		}
	}

	return result
}
