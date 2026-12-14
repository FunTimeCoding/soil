package strings

func OccurrencePosition(
	value string,
	s []string,
	occurrence int,
) int {
	for k, v := range s {
		if value == v {
			if occurrence > 0 {
				occurrence--

				continue
			}

			return k
		}
	}

	return -1
}
