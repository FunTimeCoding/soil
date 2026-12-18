package unit

import (
	"errors"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/assert"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"testing"
)

func TestDeleteWhoseRefreshFailsStillAnswersAndReports(t *testing.T) {
	s := base.New(t)
	s.Alfa().Fail(s.Alfa().Projects, errors.New("unreachable"))
	v := s.Served()
	o, e := v.Requester(t).Exchange(
		t.Context(),
		v.Target(constant.DeletePath).
			WithMethod(http.MethodPost).
			WithParameter(
				inventoryConstant.InstanceParameter,
				constant.FixtureInstance,
			).
			WithParameter(argumentConstant.Project, "1").
			WithParameter(argumentConstant.Pipeline, "10"),
	)
	assert.FatalOnError(t, e)
	soilErrors.PanicClose(o.Body)
	assert.Integer(t, http.StatusOK, o.StatusCode)
	assert.String(t, "/", o.Header.Get(webConstant.ExtendedRedirectHeader))
	assert.Count(t, 1, s.Reporter.Events())
}
