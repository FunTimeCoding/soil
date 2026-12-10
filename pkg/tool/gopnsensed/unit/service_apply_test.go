package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/opnsense/mock_client"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/unit/counting_source"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/unit/rejecting_host"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/unit/service_tester"
	"testing"
)

func TestAppliedWriteReconfiguresDnsmasq(t *testing.T) {
	c := counting_source.New(mock_client.New(t))
	defer c.Close()
	s := service_tester.New(t, c).Service()
	_, e := s.AddHost(t.Context(), request.New(), true)
	assert.FatalOnError(t, e)
	assert.FatalOnError(t, s.SetHost(t.Context(), "alfa", request.New(), true))
	assert.FatalOnError(t, s.DeleteHost(t.Context(), "alfa", true))
	assert.Integer(t, 3, c.Reconfigured())
}

func TestDeferredWriteLeavesDnsmasqAlone(t *testing.T) {
	c := counting_source.New(mock_client.New(t))
	defer c.Close()
	s := service_tester.New(t, c).Service()
	_, e := s.AddHost(t.Context(), request.New(), false)
	assert.FatalOnError(t, e)
	assert.FatalOnError(t, s.SetHost(t.Context(), "alfa", request.New(), false))
	assert.FatalOnError(t, s.DeleteHost(t.Context(), "alfa", false))
	assert.Integer(t, 0, c.Reconfigured())
}

func TestRejectedWriteLeavesDnsmasqAlone(t *testing.T) {
	c := counting_source.New(rejecting_host.New(t))
	defer c.Close()
	_, e := service_tester.New(t, c).Service().AddHost(
		t.Context(),
		request.New(),
		true,
	)
	assert.Error(t, e)
	assert.Integer(t, 0, c.Reconfigured())
}
