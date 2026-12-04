package state_tree

func stateUnion(
	first map[string]bool,
	second map[string]bool,
) map[string]bool {
	result := map[string]bool{}

	for s := range first {
		result[s] = true
	}

	for s := range second {
		result[s] = true
	}

	return result
}
