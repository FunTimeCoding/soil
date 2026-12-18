package metric

func (m *Metric) CountAnnouncement(
	host string,
	state string,
) {
	m.announcements.WithLabelValues(host, state).Inc()
}
