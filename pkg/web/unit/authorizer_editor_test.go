package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/types/renewing_authorizer"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthorizerEditorAsksAuthorizerEachRequest(t *testing.T) {
	a := renewing_authorizer.New("alfa")
	edit := web.AuthorizerEditor(a)
	first := httptest.NewRequest(http.MethodGet, constant.RootPath, nil)
	assert.FatalOnError(t, edit(t.Context(), first))
	assert.String(
		t,
		"Bearer alfa",
		first.Header.Get(constant.AuthorizationHeader),
	)
	assert.FatalOnError(t, a.Renew(t.Context()))
	second := httptest.NewRequest(http.MethodGet, constant.RootPath, nil)
	assert.FatalOnError(t, edit(t.Context(), second))
	assert.String(
		t,
		"Bearer fresh",
		second.Header.Get(constant.AuthorizationHeader),
	)
}
