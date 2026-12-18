package metric

func (m *Metric) SetWorkloads(
	source string,
	count int,
) {
	m.workloads.WithLabelValues(source).Set(float64(count))
}
