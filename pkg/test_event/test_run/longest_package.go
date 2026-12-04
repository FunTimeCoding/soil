package test_run

import "time"

func (r *Run) LongestPackage() time.Duration {
	var result time.Duration

	for _, e := range r.events {
		result = max(result, time.Duration(e.Elapsed*float64(time.Second)))
	}

	return result
}
