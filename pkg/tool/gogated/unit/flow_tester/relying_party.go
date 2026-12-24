package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/funtimecoding/soil/pkg/web/authorization/relying_server"
)

func (o *Tester) relyingParty() *relying_server.Server {
	o.t.Helper()

	if o.party != nil {
		return o.party
	}

	o.party = relying_server.New(
		o.t,
		o.server.Issuer(),
		func(callback string) (string, string) {
			r, e := o.server.Service().RegisterClient(
				o.t.Context(),
				register_client.NewFleetRequest(
					"",
					[]string{callback},
					nil,
					nil,
				),
			)
			assert.NoError(o.t, e)

			return r.ClientIdentifier, r.ClientSecret
		},
		o.server.Certificate(),
	)

	return o.party
}
