package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/unit/service_tester"
	"net/http"
	"testing"
)

func TestAuthorityCertificateChosen(t *testing.T) {
	o := service_tester.New(t)
	v := o.Service()
	first, e := v.CreateAuthorityKey(t.Context(), "alfa")
	assert.NoError(t, e)
	second, f := v.CreateAuthorityKey(t.Context(), "bravo")
	assert.NoError(t, f)
	alfa := authority_tester.Sign(first.Text)
	bravo := authority_tester.Sign(second.Text)
	taken, g := v.PutAuthorityCertificate(t.Context(), alfa)
	assert.NoError(t, g)
	assert.String(t, first.Key, taken.Key)
	_, h := v.PutAuthorityCertificate(t.Context(), bravo)
	assert.NoError(t, h)
	assert.String(t, alfa, o.Source.ChosenCertificate(constant.FixtureMount))
	assert.NoError(t, v.ChooseAuthorityCertificate(t.Context(), bravo))
	assert.String(t, bravo, o.Source.ChosenCertificate(constant.FixtureMount))
	assert.NoError(
		t,
		v.ChooseAuthorityCertificate(t.Context(), join.Empty(bravo, "\n")),
	)
	assert.String(t, bravo, o.Source.ChosenCertificate(constant.FixtureMount))
	assert.Integer(t, 1, o.Source.Choices(constant.FixtureMount))
}

func TestUnusableAuthorityCertificateNotChosen(t *testing.T) {
	o := service_tester.New(t)
	v := o.Service()
	r, e := v.CreateAuthorityKey(t.Context(), "alfa")
	assert.NoError(t, e)
	signed := authority_tester.Sign(r.Text)
	assert.True(
		t,
		not_found.Is(v.ChooseAuthorityCertificate(t.Context(), signed)),
	)
	assert.NoError(t, v.DeleteAuthorityKey(t.Context(), r.Key))
	taken, f := v.PutAuthorityCertificate(t.Context(), signed)
	assert.NoError(t, f)
	assert.String(t, "", taken.Key)
	assert.True(
		t,
		not_found.Is(v.ChooseAuthorityCertificate(t.Context(), signed)),
	)
}

func TestMalformedAuthorityCallRefused(t *testing.T) {
	o := service_tester.New(t)
	v := o.Service()
	_, e := v.CreateAuthorityKey(t.Context(), "")
	assert.True(t, validation.Is(e))
	_, f := v.PutAuthorityCertificate(t.Context(), "")
	assert.True(t, validation.Is(f))
	assert.True(t, validation.Is(v.ChooseAuthorityCertificate(t.Context(), "")))

	for _, key := range []string{"", "../issuers", "alfa/bravo", "%2e%2e"} {
		assert.True(t, validation.Is(v.DeleteAuthorityKey(t.Context(), key)))
	}

	v.WithAuthority("")
	_, g := v.CreateAuthorityKey(t.Context(), "alfa")
	assert.True(t, not_configured.Is(g))
	assert.StringContains(t, "no authority", g.Error())
}

func TestAuthorityThroughClient(t *testing.T) {
	s := base.New(t)
	c := s.Client()
	r, e := c.CreateAuthorityKey(
		t.Context(),
		client.AuthorityKeyBody{CommonName: "alfa"},
	)
	assert.NoError(t, e)
	signed := client.AuthorityCertificate{
		Certificate: authority_tester.Sign(r.Request),
	}
	assert.True(
		t,
		not_found.Is(c.ChooseAuthorityCertificate(t.Context(), signed)),
	)
	taken, f := c.PutAuthorityCertificate(t.Context(), signed)
	assert.NoError(t, f)
	assert.String(t, r.Key, taken.Key)
	assert.NoError(t, c.ChooseAuthorityCertificate(t.Context(), signed))
	spare, g := c.CreateAuthorityKey(
		t.Context(),
		client.AuthorityKeyBody{CommonName: "bravo"},
	)
	assert.NoError(t, g)
	assert.NoError(t, c.DeleteAuthorityKey(t.Context(), spare.Key))
	assert.Strings(t, []string{r.Key}, s.Source.HeldKeys(constant.FixtureMount))
	_, h := c.CreateAuthorityKey(t.Context(), client.AuthorityKeyBody{})
	assert.True(t, validation.Is(h))
	assert.Count(t, 0, s.Reporter.Events())
}

func TestProvenCallerReachesAuthorityAlone(t *testing.T) {
	s := base.New(t)
	assert.Integer(
		t,
		http.StatusOK,
		s.Status(
			http.MethodPost,
			"/api/authority/key",
			constant.FixtureAccountToken,
			`{"commonName":"alfa"}`,
		),
	)

	for _, path := range []string{
		"/api/status",
		"/api/secrets",
		"/api/secret?path=alfa",
		"/api/secret/value?path=alfa&key=bravo",
	} {
		assert.Integer(
			t,
			http.StatusUnauthorized,
			s.Status(http.MethodGet, path, constant.FixtureAccountToken, ""),
		)
	}

	assert.Integer(
		t,
		http.StatusUnauthorized,
		s.Status(
			http.MethodPost,
			"/api/authority/key",
			"stranger",
			`{"commonName":"alfa"}`,
		),
	)
}
