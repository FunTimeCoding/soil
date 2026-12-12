package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/known_users_fake"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/user_detail_fake"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCreateSilenceAuthoredByCaller(t *testing.T) {
	a := alert_tester.New(t)
	x := guard.WithPrincipal(
		httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil),
		actor.NewService("kilo"),
	).Context()
	_, e := a.Service().CreateSilence(x, "alfa", "Watchdog", nil, "", time.Hour)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"kilo"}, a.Alfa().Alertmanager.Authors)
}

func TestCreateSilenceWithoutCallerAuthoredByDaemon(t *testing.T) {
	a := alert_tester.New(t)
	_, e := a.Service().CreateSilence(
		t.Context(),
		"alfa",
		"Watchdog",
		nil,
		"",
		time.Hour,
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"gobserved"}, a.Alfa().Alertmanager.Authors)
}

func TestCreateSilenceByUserNamedThroughUserDetail(t *testing.T) {
	u := user_detail_fake.New(
		signed_user.New("kilo", "Yankee", "", "", time.Time{}),
	)
	k := known_users_fake.New()
	a := alert_tester.New(
		t,
		alert_tester.WithUserDetail(u),
		alert_tester.WithKnownUsers(k),
	)
	_, e := a.Service().CreateSilence(
		alert_tester.UserContext(t, "kilo", "lima"),
		"alfa",
		"Watchdog",
		nil,
		"",
		time.Hour,
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"Yankee"}, a.Alfa().Alertmanager.Authors)
	assert.Strings(t, []string{"lima"}, u.Asked)
	assert.String(t, "Yankee", k.Known["kilo"])
}

func TestCreateSilenceByUserFallsBackToKnownName(t *testing.T) {
	u := user_detail_fake.New(nil)
	u.Failure = errors.New("gate unreachable")
	k := known_users_fake.New()
	k.Known["kilo"] = "November"
	a := alert_tester.New(
		t,
		alert_tester.WithUserDetail(u),
		alert_tester.WithKnownUsers(k),
	)
	_, e := a.Service().CreateSilence(
		alert_tester.UserContext(t, "kilo", "lima"),
		"alfa",
		"Watchdog",
		nil,
		"",
		time.Hour,
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"November"}, a.Alfa().Alertmanager.Authors)
}

func TestCreateSilenceByUnknownUserNamedBySubject(t *testing.T) {
	u := user_detail_fake.New(
		signed_user.New("oscar", "Papa", "", "", time.Time{}),
	)
	a := alert_tester.New(
		t,
		alert_tester.WithUserDetail(u),
		alert_tester.WithKnownUsers(known_users_fake.New()),
	)
	_, e := a.Service().CreateSilence(
		alert_tester.UserContext(t, "kilo", "lima"),
		"alfa",
		"Watchdog",
		nil,
		"",
		time.Hour,
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"kilo"}, a.Alfa().Alertmanager.Authors)
}
