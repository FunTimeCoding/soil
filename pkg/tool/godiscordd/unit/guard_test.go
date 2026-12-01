package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/unit/service_tester"
	"testing"
)

func TestGuard(t *testing.T) {
	v := service_tester.New(t).Served()
	v.VerifyBase(t)
	v.VerifyModelContext(t)
	v.VerifyFavicon(t)
	v.VerifyOpen(t, "/")
}
