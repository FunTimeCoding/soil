package outcome

import "time"

func Leases(
	source string,
	count int,
	swept int64,
	took time.Duration,
) *Outcome {
	return &Outcome{
		Source: source,
		Leases: true,
		Count:  count,
		Swept:  swept,
		Took:   took,
	}
}
