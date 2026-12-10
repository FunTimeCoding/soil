package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/opnsense/mock_client"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/unit/service_tester"
	"testing"
)

func TestAppliedWriteReconfiguresDnsmasq(t *testing.T) {
	c := mock_client.New(t)
	s := service_tester.New(t, c).Service()
	_, e := s.AddHost(t.Context(), request.New(), true)
	assert.FatalOnError(t, e)
	assert.FatalOnError(t, s.SetHost(t.Context(), "alfa", request.New(), true))
	assert.FatalOnError(t, s.DeleteHost(t.Context(), "alfa", true))
	assert.Strings(
		t,
		[]string{
			"ReconfigureDnsmasq",
			"ReconfigureDnsmasq",
			"DeleteHost alfa",
			"ReconfigureDnsmasq",
		},
		c.Calls(),
	)
}

func TestDeferredWriteLeavesDnsmasqAlone(t *testing.T) {
	c := mock_client.New(t)
	s := service_tester.New(t, c).Service()
	_, e := s.AddHost(t.Context(), request.New(), false)
	assert.FatalOnError(t, e)
	assert.FatalOnError(t, s.SetHost(t.Context(), "alfa", request.New(), false))
	assert.FatalOnError(t, s.DeleteHost(t.Context(), "alfa", false))
	assert.Strings(t, []string{"DeleteHost alfa"}, c.Calls())
}

func TestRejectedWriteLeavesDnsmasqAlone(t *testing.T) {
	c := mock_client.New(t)
	c.Fail(c.AddHost, validation.New("host rejected: ip: invalid address"))
	_, e := service_tester.New(t, c).Service().AddHost(
		t.Context(),
		request.New(),
		true,
	)
	assert.Error(t, e)
	assert.Count(t, 0, c.Calls())
}
