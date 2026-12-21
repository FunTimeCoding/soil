package embedder_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/embed"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/external/embed_counter"
	queryd "github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/service"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
)

func (o *Tester) Service() *service.Service {
	o.t.Helper()

	if o.service == nil {
		probe := embed.NewEnvironment()
		defer probe.Close()
		assert.SkipOutage(o.t, probe.Reachable(o.t.Context()))
		o.service = service_tester.New(
			o.t,
			service_tester.WithEmbedder(
				func() face.ReachableEmbedder { return embed.NewEnvironment() },
			),
			service_tester.WithEmbedCounter(
				func() queryd.EmbedCounter {
					result, e := embed_counter.NewEnvironment()
					assert.NoError(o.t, e)

					return result
				},
			),
		).Service()
	}

	return o.service
}
