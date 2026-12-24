package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
)

func TestUserQueryReadsEachCriterion(t *testing.T) {
	s := base.New(t).Store()
	found, e := s.User(t.Context(), user_query.New().Mail(constant.FixtureMail))
	assert.NoError(t, e)
	identified, f := s.User(
		t.Context(),
		user_query.New().Identifier(found.Identifier),
	)
	assert.NoError(t, f)
	assert.String(t, found.Identifier, identified.Identifier)
}

func TestUserQueryLastCriterionWins(t *testing.T) {
	s := base.New(t).Store()
	u, e := s.User(
		t.Context(),
		user_query.New().Identifier("no-such-user").Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	assert.NotNil(t, u)
}

func TestUserQueryWithoutCriterionIsRefused(t *testing.T) {
	_, e := base.New(t).Store().User(t.Context(), user_query.New())
	assert.True(t, validation.Is(e))
}

func TestUserQueryUnknownMailIsNil(t *testing.T) {
	u, e := base.New(t).Store().User(
		t.Context(),
		user_query.New().Mail("nobody@example.test"),
	)
	assert.NoError(t, e)
	assert.Nil(t, u)
}
