package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"testing"
)

func TestGuard(t *testing.T) {
	v := base.New(t, service_tester.WithInstances("alfa", "bravo")).Served()
	v.VerifyBase(t)
	v.VerifyModelContext(t)
	v.VerifyOpen(t, "/")
	v.VerifyFavicon(t)
}
