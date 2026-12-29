package concern_board

func (b *Board) CardCount() int {
	result := 0

	for _, c := range b.Cards {
		if len(c.Concerns) > 0 {
			result++
		}
	}

	return result
}
