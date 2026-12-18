package metric

func (m *Metric) CountSweptWorkloads(
	source string,
	swept int64,
) {
	m.sweptWorkloads.WithLabelValues(source).Add(float64(swept))
}
