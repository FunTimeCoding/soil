package outage_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func NewVault(
	t *testing.T,
	r *memory.Memory,
	bodies map[string]string,
) (*model_context_server.Server, func() error) {
	t.Helper()
	c := mock_client.New()
	s := base.New(t, service_tester.WithReporter(r)).WithVault(c)
	root := authority_tester.NewRoot()
	server_tester.New(t).PostRoot(
		s.GeneratedClient(),
		authority_tester.Armor(root),
	)
	b := server_tester.VaultBody()
	opened, e := s.GeneratedClient().PostAuthorityRequestWithResponse(
		t.Context(),
		client.PostAuthorityRequestJSONRequestBody{
			Name:            b.Name,
			CommonName:      b.CommonName,
			PermittedDomain: b.PermittedDomain,
		},
	)
	assert.NoError(t, e)
	assert.FatalNotNil(t, opened.JSON200)
	bodies["PostAuthorityRequestCertificate"] = string(
		notation.Marshal(
			client.CompletionBody{
				Certificate: authority_tester.SignIntermediate(
					root,
					opened.JSON200.Request,
					nil,
				),
			},
		),
	)
	c.Failure = outage_tester.RefusedDial()

	return s.Served(), outage_tester.New(t).Guard(
		s.Daemon().Workers(),
		constant.VaultPeer,
	).Unavailable
}
