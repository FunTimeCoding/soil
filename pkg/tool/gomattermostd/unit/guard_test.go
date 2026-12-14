package unit

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/service_tester"
	"testing"
)

func TestGuard(t *testing.T) {
	o := service_tester.New(t)
	v := model_context_server.New(t, o.Web())
	v.Mount(o.Daemon())
	defer v.Close()
	v.VerifyBase(t)
	v.VerifyModelContext(t)
}
