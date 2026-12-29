package unit

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/request_tester"
	"testing"
)

func TestInvalidatedCodeInvalidationRefused(t *testing.T) {
	s := base.New(t).Store()
	q := request_tester.New("request", "alfa")
	assert.NoError(t, s.CreateAuthorizeCodeSession(t.Context(), "kilo", q))
	assert.NoError(t, s.InvalidateAuthorizeCodeSession(t.Context(), "kilo"))
	assert.ErrorIs(
		t,
		s.InvalidateAuthorizeCodeSession(t.Context(), "kilo"),
		oauth2.ErrInvalidatedAuthorizeCode,
	)
}
