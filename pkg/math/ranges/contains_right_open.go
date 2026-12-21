package ranges

func (r Range) ContainsRightOpen(value float64) bool {
	return value >= r.L && value < r.R
}
