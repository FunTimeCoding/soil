package alert_check

import "time"

func started(v string) *time.Time {
	t, e := time.Parse(time.RFC3339, v)

	if e != nil {
		return nil
	}

	return &t
}
