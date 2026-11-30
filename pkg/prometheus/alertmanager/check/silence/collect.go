package silence

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
)

func collect(c face.AlertmanagerClient) []*silence.Silence {
	return c.MustSilences(true)
}
