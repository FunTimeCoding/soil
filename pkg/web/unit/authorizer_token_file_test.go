package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/token_file"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestTokenFileReadPerRequest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token")
	f := token_file.New(path)
	r := httptest.NewRequest(http.MethodGet, constant.RootPath, nil)
	assert.Error(t, f.Authorize(r))
	system.SaveFile(path, "alfa\n")
	assert.NoError(t, f.Authorize(r))
	assert.String(t, "Bearer alfa", r.Header.Get(constant.AuthorizationHeader))
	system.SaveFile(path, "bravo")
	assert.NoError(t, f.Authorize(r))
	assert.String(t, "Bearer bravo", r.Header.Get(constant.AuthorizationHeader))
}
