package metric

func (m *Metric) SetLeases(
	source string,
	count int,
) {
	m.leases.WithLabelValues(source).Set(float64(count))
}
