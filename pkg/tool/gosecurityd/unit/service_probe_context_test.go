package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/client/mock_client"
	"github.com/funtimecoding/soil/pkg/provision/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/security_tester"
	"testing"
)

func TestProbeStoresEveryAnswerAfterCallerLeft(t *testing.T) {
	o := security_tester.New(t)
	a := mock_client.New(constant.AnsiblePeer)
	a.SetHostResults(
		[]client.HostCommandResult{
			{
				Host:   "alfa",
				Status: "success",
				Stdout: security_tester.ProbeFixture("codename"),
			},
			{
				Host:   "bravo",
				Status: "success",
				Stdout: security_tester.ProbeFixture("codename"),
			},
		},
	)
	x, cancel := context.WithCancel(t.Context())
	a.SetAnswered(cancel)
	_, e := o.Feed(a).Probe(x, "")
	alfa, f := o.Store().System(t.Context(), "alfa")
	assert.NoError(t, f)
	assert.String(t, "trixie", alfa.Release)
	bravo, g := o.Store().System(t.Context(), "bravo")
	assert.NoError(t, g)
	assert.String(t, "trixie", bravo.Release)
	assert.NoError(t, e)
}
