package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/hetzner"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func Read(x context.Context) {
	h := hetzner.NewEnvironment()
	defer h.Close()

	for _, z := range h.Zones(x) {
		console.Format(
			"Zone: %s (ttl=%d, records=%d, status=%s)\n",
			z.Name,
			z.TTL,
			z.RecordCount,
			z.Status,
		)

		for _, r := range h.Records(x, z) {
			values := join.CommaSpace(r.Values)

			if r.TTL != nil {
				console.Format(
					"  %s %s %s (ttl=%d)\n",
					r.Type,
					r.Name,
					values,
					*r.TTL,
				)
			} else {
				console.Format("  %s %s %s\n", r.Type, r.Name, values)
			}
		}
	}
}
