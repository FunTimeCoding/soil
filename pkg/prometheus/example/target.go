package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/prometheus/common/model"
)

func Target(x context.Context) {
	c := prometheus.NewEnvironment()
	defer c.Close()
	r := c.MustTargets(x)

	for _, t := range r.Active {
		console.Format("Active: %+v\n", t.ScrapePool)
	}

	for _, t := range r.Dropped {
		address := t.DiscoveredLabels[model.AddressLabel]
		console.Format("Dropped: %+v\n", address)
	}
}
