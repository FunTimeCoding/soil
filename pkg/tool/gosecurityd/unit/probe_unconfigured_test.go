package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/base"
	"testing"
)

func TestProbeToolWithoutGoansibledIsNotConfigured(t *testing.T) {
	assert.StringContains(
		t,
		"goansibled is not configured",
		base.New(t).Tools().MustCallToolError(constant.ProbeSystems, nil),
	)
}

func TestProbeRouteWithoutGoansibledIsNotConfigured(t *testing.T) {
	_, e := base.New(t).SecurityClient().ProbeSystems(t.Context(), "")
	assert.Error(t, e)
	assert.StringContains(t, "goansibled is not configured", e.Error())
}
