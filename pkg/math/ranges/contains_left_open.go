package ranges

func (r Range) ContainsLeftOpen(value float64) bool {
	return value > r.L && value <= r.R
}
