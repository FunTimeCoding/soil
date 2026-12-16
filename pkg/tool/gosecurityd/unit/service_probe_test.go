package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/provision/client/mock_client"
	"github.com/funtimecoding/soil/pkg/provision/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/security_tester"
	"testing"
)

func TestProbeAnswersEachHostWithItsOutcome(t *testing.T) {
	o := security_tester.New(t)
	a := mock_client.New(constant.AnsiblePeer)
	a.SetHostResults(
		[]client.HostCommandResult{
			{
				Host:   "alfa",
				Status: "success",
				Stdout: security_tester.ProbeFixture("codename"),
			},
			{Host: "bravo", Status: "unreachable", Stderr: "bravo down"},
			{Host: "charlie", Status: "success", Stdout: "charlie garbled"},
		},
	)
	outcomes, e := o.Feed(a).Probe(t.Context(), "")
	assert.FatalOnError(t, e)
	assert.Count(t, 3, outcomes)
	assert.String(t, "stored", outcomes[0].Result)
	assert.FatalNotNil(t, outcomes[0].Summary)
	assert.String(t, "alfa", outcomes[0].Summary.Name)
	assert.String(t, "skipped", outcomes[1].Result)
	assert.String(t, "unreachable: bravo down", outcomes[1].Detail)
	assert.String(t, "failed", outcomes[2].Result)
	assert.Nil(t, outcomes[2].Summary)
}

func TestProbeOfOneHostAsksGoansibledForIt(t *testing.T) {
	o := security_tester.New(t)
	a := mock_client.New(constant.AnsiblePeer)
	a.SetHostResults(
		[]client.HostCommandResult{
			{
				Host:   "alfa",
				Status: "success",
				Stdout: security_tester.ProbeFixture("codename"),
			},
		},
	)
	_, e := o.Feed(a).Probe(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.Any(
		t,
		[]client.HostCommandRequest{
			{
				Command: "security_probe",
				Host:    new("alfa"),
				Source:  "gosecurityd",
			},
		},
		a.HostCommands(),
	)
}

func TestProbeOfHostOutsideInventoryIsNotFound(t *testing.T) {
	o := security_tester.New(t)
	a := mock_client.New(constant.AnsiblePeer)
	a.Fail(a.PostHostCommand, not_found.New("host", "zulu"))
	_, e := o.Feed(a).Probe(t.Context(), "zulu")
	assert.True(t, not_found.Is(e))
}
