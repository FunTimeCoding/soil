package metric

func (m *Metric) CountAnnouncement(
	place string,
	state string,
) {
	m.announcements.WithLabelValues(place, state).Inc()
}
