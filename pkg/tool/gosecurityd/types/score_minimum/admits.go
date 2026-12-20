package score_minimum

func (m Minimum) Admits(score float64) bool {
	return score >= float64(m)
}
