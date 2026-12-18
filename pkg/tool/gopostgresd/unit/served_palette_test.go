package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/service_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"testing"
)

func TestSignedInPaletteOffersBackupsAndSignOut(t *testing.T) {
	s := base.New(t, service_tester.WithInstances()).Served()
	r, e := s.UnsignedRequester(t).Exchange(
		t.Context(),
		s.Target(webConstant.PalettePath).WithCookie(s.SignIn(t)),
	)
	assert.FatalOnError(t, e)
	body, f := io.ReadAll(r.Body)
	errors.PanicClose(r.Body)
	assert.FatalOnError(t, f)
	assert.Integer(t, http.StatusOK, r.StatusCode)
	assert.StringContains(t, "Backups", string(body))
	assert.StringContains(t, "Sign out", string(body))
}
