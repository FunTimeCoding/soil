package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
	"time"
)

func TestOnlySuperUserIsAdministrator(t *testing.T) {
	b := base.New(t)
	row, e := b.Store().User(
		t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(t, e)
	assert.True(t, b.Administrator(row.Identifier))
	other, f := b.Store().CreateDirectoryUser(
		t.Context(),
		"unique-9",
		"other",
		"other@example.test",
		"Other",
	)
	assert.NoError(t, f)
	assert.False(t, b.Administrator(other.Identifier))
	assert.False(t, b.Administrator("missing"))
	assert.False(t, b.Administrator(""))
}

func TestFailingStoreIsNotAnswerAboutAdministrator(t *testing.T) {
	b := base.New(t)
	v := b.Service()
	relational.CloseMapper(b.Database())
	_, e := v.IsAdministrator(t.Context(), "anyone")
	assert.Error(t, e)
}

func TestCleanDropsOnlyExpiredLoginSessions(t *testing.T) {
	b := base.New(t)
	stale, e := b.Service().CreateLoginSession(t.Context(), "stale")
	assert.NoError(t, e)
	fresh, f := b.Service().CreateLoginSession(t.Context(), "fresh")
	assert.NoError(t, f)
	assert.NoError(
		t,
		b.Database().Model(login_session.Stub()).
			Where("identifier = ?", stale).
			Update(
				constant.CreateTimeColumn,
				time.Now().Add(-2*constant.LoginSessionLifetime),
			).Error,
	)
	assert.Count(t, 0, b.Service().Clean(t.Context()))
	var rows []login_session.LoginSession
	assert.NoError(t, b.Database().Find(&rows).Error)
	assert.Count(t, 1, rows)
	assert.String(t, fresh, rows[0].Identifier)
}

func TestCleanTickReportsEachFailure(t *testing.T) {
	b := base.New(t)
	v := b.Service()
	relational.CloseMapper(b.Database())
	r := memory.New()
	owned := operation_clock.New(
		"alfa",
		v.Clean,
		logger.New(t.Context()),
		r,
		time.Hour,
	)
	defer owned.Close()
	owned.Poll(t.Context())
	assert.Count(t, 5, r.Events())
}
