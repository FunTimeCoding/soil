package requester

import (
	"context"
	"time"
)

func pause(
	x context.Context,
	d time.Duration,
) error {
	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-x.Done():
		return x.Err()
	case <-t.C:
		return nil
	}
}
