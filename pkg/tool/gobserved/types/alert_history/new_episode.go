package alert_history

import "time"

func NewEpisode(
	start time.Time,
	end time.Time,
	labels map[string]string,
) *Episode {
	return &Episode{Start: start, End: end, Labels: labels}
}
