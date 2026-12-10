package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"testing"
)

func TestGuard(t *testing.T) {
	v := base.New(t).Served()
	v.VerifyBase(t)
	v.VerifyModelContext(t)
	v.VerifyGuarded(t, "/api/dashboards")
	v.VerifyGuarded(t, "/api/dashboards/alfa")
	v.VerifyGuarded(t, "/api/dashboards/alfa/queries")
	v.VerifyGuarded(t, "/api/dashboards/alfa/export")
}
