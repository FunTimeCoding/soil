package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
	"testing"
)

func TestPagesNeedSignInWhereThereIsSignOn(t *testing.T) {
	s := base.New(t, model_context_server.WithSignOn())
	form := []byte(url.Values{constant.Action: {"restart"}}.Encode())

	for _, page := range []string{
		"/",
		constant.EntriesPath,
		"/entry/1",
		constant.AddEntryPath,
		"/edit?id=1",
	} {
		r, e := s.ContextServer.UnsignedRequester(t).Exchange(
			t.Context(),
			s.ContextServer.Target(page).HaltRedirects(),
		)
		assert.FatalOnError(t, e)
		errors.PanicClose(r.Body)
		assert.Integer(t, http.StatusFound, r.StatusCode)
	}

	for _, post := range []string{
		constant.AddEntryPath,
		"/edit?id=1",
		"/delete?id=1",
	} {
		r, e := s.ContextServer.UnsignedRequester(t).Exchange(
			t.Context(),
			s.ContextServer.Target(post).
				WithMethod(http.MethodPost).
				WithBody(webConstant.FormEncoded, form).
				HaltRedirects(),
		)
		assert.FatalOnError(t, e)
		errors.PanicClose(r.Body)
		assert.Integer(t, http.StatusFound, r.StatusCode)
	}
}

func TestPagesOpenWithoutSignOn(t *testing.T) {
	s := base.New(t)
	assert.Integer(
		t,
		http.StatusOK,
		s.ContextServer.Status(t, constant.EntriesPath),
	)
	assert.StringContains(
		t,
		"No entries found",
		s.ContextServer.Body(t, constant.EntriesPath),
	)
}

func TestSignedInEntryRecordsUserShownByName(t *testing.T) {
	s := base.New(t, model_context_server.WithSignOn())
	cookie := s.ContextServer.SignIn(t)
	form, e := s.ContextServer.UnsignedRequester(t).Exchange(
		t.Context(),
		s.ContextServer.Target(constant.AddEntryPath).WithCookie(cookie),
	)
	assert.FatalOnError(t, e)
	page, f := io.ReadAll(form.Body)
	errors.PanicClose(form.Body)
	assert.FatalOnError(t, f)
	assert.StringNotContains(t, `name="actor"`, string(page))
	r, g := s.ContextServer.UnsignedRequester(t).Exchange(
		t.Context(),
		s.ContextServer.Target(constant.AddEntryPath).
			WithCookie(cookie).
			WithMethod(http.MethodPost).
			WithBody(
				webConstant.FormEncoded,
				[]byte(url.Values{constant.Action: {"restart"}}.Encode()),
			),
	)
	assert.FatalOnError(t, g)
	added, h := io.ReadAll(r.Body)
	errors.PanicClose(r.Body)
	assert.FatalOnError(t, h)
	assert.StringContains(
		t,
		"Entry added: restart by Alfa Bravo",
		string(added),
	)
	listed, i := s.MaintenanceClient().GetEntries(
		t.Context(),
		entry_filter.New(),
	)
	assert.FatalOnError(t, i)
	assert.Count(t, 1, listed)
	assert.String(t, "user", listed[0].ActorKind)
	assert.String(t, "Alfa Bravo", listed[0].ActorName)
}

func TestUnsignedEntryKeepsTypedNameAsSession(t *testing.T) {
	s := base.New(t)
	s.ContextServer.PostBody(
		t,
		constant.AddEntryPath,
		url.Values{constant.Action: {"restart"}, constant.Actor: {"Delta"}},
	)
	listed, e := s.MaintenanceClient().GetEntries(
		t.Context(),
		entry_filter.New(),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, listed)
	assert.String(t, "session", listed[0].ActorKind)
	assert.String(t, "Delta", listed[0].Actor)
}
