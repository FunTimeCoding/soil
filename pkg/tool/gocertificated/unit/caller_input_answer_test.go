package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"net/http"
	"testing"
)

func TestRootWithoutCountryAnswersBadRequestQuietly(t *testing.T) {
	s := base.New(t)
	b := server_tester.RootBody()
	b.Country = nil
	r := server_tester.New(t).PostAuthority(s.GeneratedClient(), b)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
	assert.FatalNotNil(t, r.JSON400)
	assert.StringContains(t, "country is required", r.JSON400.Error)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestMalformedSigningRequestAnswersBadRequestQuietly(t *testing.T) {
	s := base.New(t)
	c := s.GeneratedClient()
	server_tester.New(t).PostAuthority(c, server_tester.RootBody())
	server_tester.New(t).PostAuthority(c, server_tester.ClusterBody())
	r := server_tester.New(t).PostSigningRequest(
		c,
		&server.SigningRequestBody{
			Authority: constant.FixtureClusterAuthority,
			Kind:      server.LeafKindServer,
			Request:   "not a signing request",
		},
	)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
	assert.FatalNotNil(t, r.JSON400)
	assert.StringContains(t, "not PEM-armored", r.JSON400.Error)
	assert.Count(t, 0, s.Reporter.Events())
}
