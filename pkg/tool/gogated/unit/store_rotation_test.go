package unit

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/access_token"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/request_tester"
	"testing"
)

func TestRotatedRefreshTokenRotationRefused(t *testing.T) {
	s := base.New(t).Store()
	q := request_tester.New("request", "alfa")
	assert.FatalOnError(
		t,
		s.CreateRefreshTokenSession(t.Context(), "refresh", "access", q),
	)
	assert.FatalOnError(
		t,
		s.RotateRefreshToken(t.Context(), "request", "refresh"),
	)
	assert.ErrorIs(
		t,
		s.RotateRefreshToken(t.Context(), "request", "refresh"),
		oauth2.ErrInactiveToken,
	)
}

func TestRotationRevokesGrantAccessTokens(t *testing.T) {
	s := base.New(t).Store()
	q := request_tester.New("request", "alfa")
	assert.FatalOnError(t, s.CreateAccessTokenSession(t.Context(), "access", q))
	assert.FatalOnError(
		t,
		s.CreateRefreshTokenSession(t.Context(), "refresh", "access", q),
	)
	assert.FatalOnError(
		t,
		s.RotateRefreshToken(t.Context(), "request", "refresh"),
	)
	_, e := s.GetAccessTokenSession(t.Context(), "access", nil)
	assert.ErrorIs(t, e, oauth2.ErrInactiveToken)
}

func TestRotationLeavesOtherGrantAccessTokens(t *testing.T) {
	b := base.New(t)
	s := b.Store()
	q := request_tester.New("request", "alfa")
	other := request_tester.New("other", "alfa")
	assert.FatalOnError(
		t,
		s.CreateAccessTokenSession(t.Context(), "kept", other),
	)
	assert.FatalOnError(
		t,
		s.CreateRefreshTokenSession(t.Context(), "refresh", "access", q),
	)
	assert.FatalOnError(
		t,
		s.RotateRefreshToken(t.Context(), "request", "refresh"),
	)
	var row access_token.AccessToken
	assert.FatalOnError(
		t,
		b.Database().Where("signature = ?", "kept").Find(&row).Error,
	)
	assert.True(t, row.Active)
}

func TestRefreshTokenSessionUpdateOfUnknownTokenNotFound(t *testing.T) {
	s := base.New(t).Store()
	assert.ErrorIs(
		t,
		s.UpdateRefreshTokenSession(
			t.Context(),
			"missing",
			request_tester.New("request", "alfa"),
		),
		oauth2.ErrNotFound,
	)
}
