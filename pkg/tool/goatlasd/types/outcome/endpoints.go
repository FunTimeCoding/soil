package outcome

import "time"

func Endpoints(
	source string,
	count int,
	took time.Duration,
) *Outcome {
	return &Outcome{Source: source, Endpoints: true, Count: count, Took: took}
}
