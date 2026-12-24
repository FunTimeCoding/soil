package reader

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/status"
)

func (r *Reader) Status(x context.Context) (*status.Status, error) {
	result := status.New()
	var e error

	if result.Total, e = r.store.Count(x); e != nil {
		return nil, e
	}

	var f error

	if result.Firing, f = r.store.UnresolvedCount(x); f != nil {
		return nil, f
	}

	var g error

	if result.LatestIdentifier, g = r.store.LatestIdentifier(x); g != nil {
		return nil, g
	}

	return result, nil
}
