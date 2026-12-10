package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/opnsense/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/unit/client_tester"
	"testing"
)

func TestRejectedHostIsAnsweredAsBadRequest(t *testing.T) {
	m := memory.New()
	o := mock_client.New(t)
	o.Fail(o.AddHost, validation.New("host rejected: ip: invalid address"))
	c := client_tester.New(t, o, base.WithReporter(m))
	_, e := c.AddHost(context.Background(), client.HostRequest{}, true)
	assert.True(t, validation.Is(e))
	assert.StringContains(t, "host rejected: ip: invalid address", e.Error())
	assert.Count(t, 0, m.Events())
}
