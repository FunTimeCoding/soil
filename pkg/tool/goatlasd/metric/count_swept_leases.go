package metric

func (m *Metric) CountSweptLeases(
	source string,
	swept int64,
) {
	m.sweptLeases.WithLabelValues(source).Add(float64(swept))
}
