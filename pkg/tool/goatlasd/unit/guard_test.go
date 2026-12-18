package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/base"
	"testing"
)

func TestGuard(t *testing.T) {
	v := base.New(t).Served()
	defer v.Close()
	v.VerifyBase(t)
	v.VerifyGuarded(t, "/api/workloads")
	v.VerifyGuarded(t, "/api/hosts")
	v.VerifyGuarded(t, "/api/leases")
	v.VerifyGuarded(t, "/api/dependencies")
	v.VerifyFavicon(t)
	v.VerifySignIn(t)
}
