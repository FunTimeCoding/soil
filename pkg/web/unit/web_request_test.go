package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthorization(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, constant.RootPath, nil)
	web.Bearer(r, stringsConstant.UpperAlfa)
	assert.Any(t, http.Header{"Authorization": {"Bearer Alfa"}}, r.Header)
	r = httptest.NewRequest(http.MethodGet, constant.RootPath, nil)
	web.Token(r, stringsConstant.UpperAlfa)
	assert.Any(t, http.Header{"Authorization": {"Token Alfa"}}, r.Header)
}
