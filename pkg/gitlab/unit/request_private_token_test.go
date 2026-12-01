package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/gitlab/request"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPrivateToken(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, webConstant.RootPath, nil)
	request.PrivateToken(r, "test")
	assert.Any(t, http.Header{"Private-Token": {"test"}}, r.Header)
}
