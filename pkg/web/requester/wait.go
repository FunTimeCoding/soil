package requester

import (
	"context"
	"time"
)

func (r *Requester) wait(x context.Context) error {
	if r.pace == nil {
		return nil
	}

	reservation := r.pace.Reserve()
	timer := time.NewTimer(reservation.Delay())
	defer timer.Stop()

	select {
	case <-x.Done():
		reservation.Cancel()

		return x.Err()
	case <-timer.C:
		return nil
	}
}
