package release

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors/sentry/check/release/option"
	"github.com/funtimecoding/soil/pkg/errors/sentry/face"
)

func Check(
	o *option.Release,
	c face.SentryClient,
) {
	releases := collect(c, o)

	for _, r := range releases {
		console.Format(
			"%s | created %s | last event %s | %d new issues\n",
			r.Version,
			moment(r.DateCreated),
			moment(r.LastEvent),
			r.NewGroups,
		)
	}

	console.Format("Releases: %d\n", len(releases))
}
