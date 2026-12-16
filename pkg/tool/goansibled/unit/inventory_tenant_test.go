package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/unit/service_tester"
	"net/http"
	"testing"
)

func TestApplyAsksInventoryForItsTenant(t *testing.T) {
	o := service_tester.New(
		t,
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				r *http.Request,
			) {
				if r.URL.Query().Get("tenant") != "golf,hotel" {
					w.WriteHeader(http.StatusBadRequest)

					return
				}

				_, e := w.Write([]byte(constant.FixtureMarkup))
				errors.PanicOnError(e)
			},
		),
		service_tester.WithTenant("golf,hotel"),
	)
	o.Service()
	assert.String(t, "success", o.AwaitRun().Status)
}
