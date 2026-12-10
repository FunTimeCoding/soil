package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestUnreachableInstanceFailsFastWithoutBeingAskedAgain(t *testing.T) {
	o := service_tester.New(
		t,
		service_tester.WithInstances(
			constant.FixtureInstance,
			constant.FixtureOtherInstance,
		),
	)
	s := o.Service()
	alfa := o.Alfa()
	alfa.Fail(alfa.Projects, outage_tester.RefusedDial())
	_, e := s.Projects(t.Context(), constant.FixtureInstance, "")
	assert.True(t, unavailable.Is(e))
	alfa.Fail(alfa.Projects, nil)
	_, f := s.Projects(t.Context(), constant.FixtureInstance, "")
	assert.True(t, unavailable.Is(f))
	assert.StringContains(t, "gitlab:alfa unreachable since", f.Error())
	_, g := s.Projects(t.Context(), constant.FixtureOtherInstance, "")
	assert.FatalOnError(t, g)
}
