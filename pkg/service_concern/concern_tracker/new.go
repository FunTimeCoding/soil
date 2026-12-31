package concern_tracker

import "time"

func New(
	clock func() time.Time,
	page string,
	o ...Option,
) *Tracker {
	result := &Tracker{clock: clock, page: page}

	for _, f := range o {
		f(result)
	}

	return result
}
