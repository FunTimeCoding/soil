package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/opnsense/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/unit/base"
	"testing"
)

func TestRejectedHostIsAnsweredQuietlyOverModelContext(t *testing.T) {
	o := mock_client.New(t)
	o.Fail(o.AddHost, validation.New("host rejected: ip: invalid address"))
	b := base.New(t, o)
	c := b.Tools()
	assert.String(
		t,
		"host rejected: ip: invalid address",
		c.MustCallToolError(
			constant.AddHost,
			map[string]any{constant.ParameterHost: "alfa"},
		),
	)
	assert.Count(t, 0, b.Reporter.Events())
}
