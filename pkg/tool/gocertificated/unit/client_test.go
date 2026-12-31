package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	generated "github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestClientChecksEndpointThroughDaemon(t *testing.T) {
	s := base.New(t).Served()
	var c face.Client = client.New(
		locator.New("localhost").Port(s.Port).Insecure(),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	defer c.Close()
	assert.NoError(t, c.Reachable(t.Context()))
	r, e := c.CheckCertificate(
		t.Context(),
		&generated.GetCheckParams{Host: "localhost", Port: new(s.Port)},
	)
	assert.NoError(t, e)
	assert.Integer(t, s.Port, r.Port)
	assert.True(t, r.Failure != "")
	_, f := c.CheckCertificate(
		t.Context(),
		&generated.GetCheckParams{Host: "localhost", Port: new(0)},
	)
	assert.True(t, validation.Is(f))
}
