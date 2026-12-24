package unit

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAnswerIsStoredAfterRequestEnded(t *testing.T) {
	s := base.New(t)
	d, e := s.Store.Store.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		[]string{"narrow", "wide"},
		nil,
	)
	assert.NoError(t, e)
	m := http.NewServeMux()
	s.Daemon().Mount(
		guard.New(m, []string{generativeConstant.ModelContextTestToken}),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	form := url.Values{
		constant.ValueParameter: {"wide"},
		constant.KindParameter:  {string(constant.InputKindChoice)},
	}
	q := httptest.NewRequestWithContext(
		x,
		http.MethodPost,
		fmt.Sprintf(
			"%s?%s=%d",
			constant.DecidePath,
			constant.IdentifierParameter,
			d.Identifier,
		),
		strings.NewReader(form.Encode()),
	)
	q.Header.Set(webConstant.ContentTypeHeader, webConstant.FormEncoded)
	m.ServeHTTP(httptest.NewRecorder(), q)
	stored, f := s.Store.Store.Decision(t.Context(), d.Identifier)
	assert.NoError(t, f)
	assert.String(t, "wide", stored.Input)
}

func TestReplyIsStoredAfterRequestEnded(t *testing.T) {
	s := base.New(t)
	d, e := s.Store.Store.PushDecision(
		t.Context(),
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	m := http.NewServeMux()
	s.Daemon().Mount(
		guard.New(m, []string{generativeConstant.ModelContextTestToken}),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	form := url.Values{constant.ContentParameter: {"wide, but only on mondays"}}
	q := httptest.NewRequestWithContext(
		x,
		http.MethodPost,
		fmt.Sprintf(
			"%s?%s=%d",
			constant.ReplyPath,
			constant.IdentifierParameter,
			d.Identifier,
		),
		strings.NewReader(form.Encode()),
	)
	q.Header.Set(webConstant.ContentTypeHeader, webConstant.FormEncoded)
	m.ServeHTTP(httptest.NewRecorder(), q)
	stored, f := s.Store.Store.Decision(t.Context(), d.Identifier)
	assert.NoError(t, f)
	assert.Count(t, 1, stored.Turns)
	assert.String(t, "wide, but only on mondays", stored.Turns[0].Content)
}
