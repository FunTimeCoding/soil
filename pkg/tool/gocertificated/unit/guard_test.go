package unit

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"testing"
)

func TestGuard(t *testing.T) {
	c := base.New(t).Served()
	c.VerifyBase(t)
	c.VerifyGuarded(t, "/api/certificates")
	c.VerifyGuarded(t, "/api/check?host=localhost")
	c.VerifyFavicon(t)
	c.VerifyModelContext(t)
	c.VerifyLogin(t)
}
