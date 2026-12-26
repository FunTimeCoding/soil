package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	opnsenseConstant "github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/opnsense/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/unit/client_tester"
	"testing"
)

func TestClientReadsDaemon(t *testing.T) {
	c := client_tester.New(t, mock_client.New())
	_, e := c.ListLeases(t.Context(), "")
	assert.NoError(t, e)
	assert.NoError(t, c.Reachable(t.Context()))
}

func TestClientAnswersRejectedHostAsValidation(t *testing.T) {
	m := mock_client.New()
	m.Fail(m.AddHost, validation.New("host rejected: ip: invalid address"))
	c := client_tester.New(t, m)
	_, e := c.AddHost(t.Context(), client.HostRequest{}, true)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "host rejected: ip: invalid address", e.Error())
}

func TestClientAnswersUnknownHostAsNotFound(t *testing.T) {
	m := mock_client.New()
	m.Fail(m.DeleteHost, not_found.New(opnsenseConstant.HostSubject, "alfa"))
	c := client_tester.New(t, m)
	assert.True(t, not_found.Is(c.DeleteHost(t.Context(), "alfa", true)))
	assert.Strings(t, []string{"DeleteHost alfa"}, m.Calls())
}

func TestClientAcceptsNoContentWrite(t *testing.T) {
	c := client_tester.New(t, mock_client.New())
	assert.NoError(
		t,
		c.SetHost(t.Context(), "alfa", client.HostRequest{}, false),
	)
	assert.NoError(t, c.ReconfigureDnsmasq(t.Context()))
}
