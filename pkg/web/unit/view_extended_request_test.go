package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/unit/view_tester"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExtendedRequestExcludesHistoryRestore(t *testing.T) {
	v := view_tester.New()
	q := httptest.NewRequest(http.MethodGet, "/alfa", nil)
	assert.False(t, v.IsExtendedRequest(q))
	q.Header.Set(constant.ExtendedRequestHeader, "true")
	assert.True(t, v.IsExtendedRequest(q))
	q.Header.Set(constant.ExtendedRestoreHeader, "true")
	assert.False(t, v.IsExtendedRequest(q))
}
