package comparison

func Compare(
	before string,
	after string,
) *Comparison {
	oldCounts, oldOrder := wordCounts(before)
	newCounts, newOrder := wordCounts(after)
	seen := map[string]bool{}
	result := &Comparison{}

	for _, title := range append(oldOrder, newOrder...) {
		if seen[title] {
			continue
		}

		seen[title] = true
		c := &Change{Title: title}
		c.Removed, c.RemovedCount = wordDifference(
			oldCounts[title],
			newCounts[title],
		)
		c.Added, c.AddedCount = wordDifference(
			newCounts[title],
			oldCounts[title],
		)

		if c.RemovedCount > 0 || c.AddedCount > 0 {
			result.Changes = append(result.Changes, c)
		}
	}

	result.Removed, result.Added = overallDifference(oldCounts, newCounts)

	return result
}
