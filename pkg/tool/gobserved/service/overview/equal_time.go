package overview

import "time"

func equalTime(
	a *time.Time,
	b *time.Time,
) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.Equal(*b)
}
