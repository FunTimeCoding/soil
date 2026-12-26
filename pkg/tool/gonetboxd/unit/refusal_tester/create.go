package refusal_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/service_tester"
	"testing"
)

func Create(
	t *testing.T,
	refusal error,
) (int, int) {
	t.Helper()
	m := mock_client.New()
	m.Fail(m.CreateSite, refusal)
	s := base.New(t, service_tester.WithClient(m))
	response, e := s.GeneratedClient().CreateSiteWithResponse(
		t.Context(),
		client.CreateSiteJSONRequestBody{Name: "alfa"},
	)
	assert.NoError(t, e)

	return response.StatusCode(), len(s.Reporter.Events())
}
