package goname

import (
	"context"
	"github.com/funtimecoding/soil/pkg/hetzner"
	"github.com/funtimecoding/soil/pkg/hetzner/zone"
	"github.com/funtimecoding/soil/pkg/terminal"
)

func findZone(
	x context.Context,
	c *hetzner.Client,
	name string,
	t *terminal.Terminal,
) *zone.Zone {
	for _, z := range c.Zones(x) {
		if z.Name == name {
			return z
		}
	}

	t.Exitf("zone not found: %s\n", name)

	return nil
}
