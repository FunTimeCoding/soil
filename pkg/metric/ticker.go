package metric

import "github.com/funtimecoding/soil/pkg/face"

func ticker(w face.Worker) face.Ticker {
	if t, okay := w.(face.Ticker); okay {
		return t
	}

	if s, okay := w.(face.TickerSource); okay {
		return s.Ticker()
	}

	return nil
}
