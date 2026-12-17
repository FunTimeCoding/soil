package face

import (
	"context"
	"time"
)

type FloatSource interface {
	QueryFloat(
		x context.Context,
		q string,
		t time.Time,
	) (float64, error)
}
