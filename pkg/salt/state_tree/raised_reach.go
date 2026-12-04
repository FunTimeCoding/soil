package state_tree

func raisedReach(
	reach map[string]bool,
	queue []string,
	states []string,
) []string {
	for _, s := range states {
		if !reach[s] {
			reach[s] = true
			queue = append(queue, s)
		}
	}

	return queue
}
