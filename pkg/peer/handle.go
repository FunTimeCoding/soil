package peer

import "github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"

func (g *Guard) handle(e error) {
	g.outages.Handle(
		g.name,
		e,
		func(x *outage_edge.Edge) { g.logger.Plain("%s", x) },
		func(f error) {
			if g.outages.Reportable(f) {
				g.reporter.CaptureException(f)
			}
		},
	)

	if g.Unavailable() != nil {
		g.awaken()
	}
}
