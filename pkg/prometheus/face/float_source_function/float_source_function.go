package float_source_function

import (
	"context"
	"time"
)

type FloatSourceFunction func(
	x context.Context,
	q string,
	t time.Time,
) (float64, error)
