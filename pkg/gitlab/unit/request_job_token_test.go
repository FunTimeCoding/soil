package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/gitlab/request"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJobToken(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, webConstant.RootPath, nil)
	request.JobToken(r, "test")
	assert.Any(t, http.Header{"Job-Token": {"test"}}, r.Header)
}
