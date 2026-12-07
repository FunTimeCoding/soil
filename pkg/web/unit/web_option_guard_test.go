package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/web/authorization/authorization_tester"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"net/http"
	"testing"
)

func TestGuardMountsSignOnOnlyWhenOptionCarriesIt(t *testing.T) {
	signed := option.New("", "token")
	signed.Authorization = func() *client.Client {
		return authorization_tester.Client(t, "https://service.test/callback")
	}
	m := http.NewServeMux()
	g, release := signed.Guard(m, memory.New(), "")
	t.Cleanup(release)
	assert.True(t, g.HasSession())
	assert.Integer(
		t,
		http.StatusFound,
		web_tester.Served(m, constant.SignInPath).Code,
	)
	plain := http.NewServeMux()
	p, done := option.New("", "token").Guard(plain, memory.New(), "")
	t.Cleanup(done)
	assert.False(t, p.HasSession())
	assert.Integer(
		t,
		http.StatusNotFound,
		web_tester.Served(plain, constant.SignInPath).Code,
	)
	assert.Panic(t, func() { p.Session("GET /target", web_tester.Serve) })
}
