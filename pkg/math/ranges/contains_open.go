package ranges

func (r Range) ContainsOpen(value float64) bool {
	return value > r.L && value < r.R
}
