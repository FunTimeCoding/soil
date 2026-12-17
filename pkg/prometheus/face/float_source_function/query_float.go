package float_source_function

import (
	"context"
	"time"
)

func (f FloatSourceFunction) QueryFloat(
	x context.Context,
	q string,
	t time.Time,
) (float64, error) {
	return f(x, q, t)
}
