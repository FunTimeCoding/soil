package time_bound

import "time"

func Parse(
	raw string,
	now time.Time,
) (time.Time, error) {
	d, e := time.ParseDuration(raw)

	if e == nil {
		return now.Add(-d), nil
	}

	return time.Parse(time.RFC3339, raw)
}
