package screen

import "strconv"

func parameter(
	parameters []string,
	index int,
) int {
	if index >= len(parameters) {
		return 1
	}

	result, e := strconv.Atoi(parameters[index])

	if e != nil || result < 1 {
		return 1
	}

	return result
}
