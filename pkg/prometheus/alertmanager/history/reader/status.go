package reader

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/status"

func (r *Reader) Status() (*status.Status, error) {
	result := status.New()
	var e error

	if result.Total, e = r.store.Count(); e != nil {
		return nil, e
	}

	var f error

	if result.Firing, f = r.store.UnresolvedCount(); f != nil {
		return nil, f
	}

	var g error

	if result.LatestIdentifier, g = r.store.LatestIdentifier(); g != nil {
		return nil, g
	}

	return result, nil
}
