package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/outage_server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/client/mock_client"
	gosecretdConstant "github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	authority "github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"go.uber.org/goleak"
	"net/http"
	"testing"
)

func TestVaultMakesRequest(t *testing.T) {
	c := mock_client.New()
	v := service_tester.New(t, service_tester.WithVault(c)).
		RegisterRoot(authority_tester.NewRoot())
	q, e := v.RequestAuthority(t.Context(), server_tester.VaultBody())
	assert.NoError(t, e)
	assert.String(t, "Example Issuing CA", q.CommonName)
	assert.StringContains(t, "BEGIN CERTIFICATE REQUEST", q.Text)
	assert.Strings(
		t,
		[]string{q.VaultKey},
		c.Vault.HeldKeys(gosecretdConstant.FixtureMount),
	)
	_, f := v.RequestAuthority(t.Context(), server_tester.VaultBody())
	assert.True(t, conflict.Is(f))
	assert.Count(t, 1, c.Vault.HeldKeys(gosecretdConstant.FixtureMount))
}

func TestUnusableVaultRequestRefused(t *testing.T) {
	c := mock_client.New()
	v := service_tester.New(t, service_tester.WithVault(c)).
		RegisterRoot(authority_tester.NewRoot())

	for name, change := range map[string]func(*server.AuthorityRequestBody){
		"request given": func(b *server.AuthorityRequestBody) {
			b.Request = server_tester.RequestBody().Request
		},
		"no common name": func(b *server.AuthorityRequestBody) {
			b.CommonName = nil
		},
		"common name beside request": func(b *server.AuthorityRequestBody) {
			b.Name = constant.FixtureCodeAuthority
			b.Request = server_tester.RequestBody().Request
		},
	} {
		t.Run(
			name,
			func(t *testing.T) {
				b := server_tester.VaultBody()
				change(b)
				_, e := v.RequestAuthority(t.Context(), b)
				assert.True(t, validation.Is(e))
				assert.Count(
					t,
					0,
					c.Vault.HeldKeys(gosecretdConstant.FixtureMount),
				)
			},
		)
	}

	_, f := v.CreateAuthority(t.Context(), server_tester.ClusterBody())
	assert.True(t, validation.Is(f))
	assert.StringContains(t, "request it instead", f.Error())
}

func TestVaultReconciledAfterCompletion(t *testing.T) {
	c := mock_client.New()
	root := authority_tester.NewRoot()
	v := service_tester.New(t, service_tester.WithVault(c)).RegisterRoot(root)
	assert.NoError(t, v.ReconcileIssuer(t.Context()))
	complete := func() string {
		q, e := v.RequestAuthority(t.Context(), server_tester.VaultBody())
		assert.NoError(t, e)
		r, f := v.CompleteAuthority(
			t.Context(),
			q.Name,
			authority_tester.SignIntermediate(root, q.Text, nil),
		)
		assert.NoError(t, f)
		assert.String(t, "vault", string(r.KeyPlace()))
		assert.String(t, q.VaultKey, r.VaultKey)

		return r.Certificate
	}
	first := complete()
	assert.NoError(t, v.ReconcileIssuer(t.Context()))
	assert.String(
		t,
		first,
		c.Vault.ChosenCertificate(gosecretdConstant.FixtureMount),
	)
	second := complete()
	assert.String(
		t,
		first,
		c.Vault.ChosenCertificate(gosecretdConstant.FixtureMount),
	)
	assert.NoError(t, v.ReconcileIssuer(t.Context()))
	assert.String(
		t,
		second,
		c.Vault.ChosenCertificate(gosecretdConstant.FixtureMount),
	)
}

func TestVaultLeavesSecondSignature(t *testing.T) {
	c := mock_client.New()
	root := authority_tester.NewRoot()
	v := service_tester.New(t, service_tester.WithVault(c)).RegisterRoot(root)
	q, e := v.RequestAuthority(t.Context(), server_tester.VaultBody())
	assert.NoError(t, e)
	lost := authority_tester.SignIntermediate(root, q.Text, nil)
	taken, f := c.PutAuthorityCertificate(
		t.Context(),
		authority.AuthorityCertificate{Certificate: lost},
	)
	assert.NoError(t, f)
	assert.String(t, q.VaultKey, taken.Key)
	won := authority_tester.SignIntermediate(root, q.Text, nil)
	_, g := v.CompleteAuthority(t.Context(), q.Name, won)
	assert.NoError(t, g)
	assert.String(
		t,
		lost,
		c.Vault.ChosenCertificate(gosecretdConstant.FixtureMount),
	)
	assert.NoError(t, v.ReconcileIssuer(t.Context()))
	assert.String(
		t,
		won,
		c.Vault.ChosenCertificate(gosecretdConstant.FixtureMount),
	)
}

func TestVaultWithoutRequestedKeyRefused(t *testing.T) {
	c := mock_client.New()
	root := authority_tester.NewRoot()
	v := service_tester.New(t, service_tester.WithVault(c)).RegisterRoot(root)
	q, e := v.RequestAuthority(t.Context(), server_tester.VaultBody())
	assert.NoError(t, e)
	assert.NoError(t, c.DeleteAuthorityKey(t.Context(), q.VaultKey))
	_, f := v.CompleteAuthority(
		t.Context(),
		q.Name,
		authority_tester.SignIntermediate(root, q.Text, nil),
	)
	assert.True(t, validation.Is(f))
	assert.StringContains(t, "no longer has the key", f.Error())
	_, g := v.Authority(t.Context(), q.Name)
	assert.True(t, not_found.Is(g))
}

func TestRebuiltVaultReported(t *testing.T) {
	root := authority_tester.NewRoot()
	o := service_tester.New(t, service_tester.WithVault(mock_client.New()))
	v := o.RegisterRoot(root)
	q, e := v.RequestAuthority(t.Context(), server_tester.VaultBody())
	assert.NoError(t, e)
	signed := authority_tester.SignIntermediate(root, q.Text, nil)
	_, f := v.CompleteAuthority(t.Context(), q.Name, signed)
	assert.NoError(t, f)
	empty := mock_client.New()
	o.ReplaceVault(empty)
	assert.StringContains(
		t,
		"no usable issuer",
		v.ReconcileIssuer(t.Context()).Error(),
	)
	_, g := empty.PutAuthorityCertificate(
		t.Context(),
		authority.AuthorityCertificate{Certificate: signed},
	)
	assert.NoError(t, g)
	assert.StringContains(
		t,
		"no usable issuer",
		v.ReconcileIssuer(t.Context()).Error(),
	)
}

func TestOfflineAuthorityUnreconciled(t *testing.T) {
	root := authority_tester.NewRoot()
	o := service_tester.New(t)
	v := o.RegisterRoot(root)
	b := server_tester.RequestBody()
	_, e := v.RequestAuthority(t.Context(), b)
	assert.NoError(t, e)
	_, f := v.CompleteAuthority(
		t.Context(),
		b.Name,
		authority_tester.SignIntermediate(root, *b.Request, nil),
	)
	assert.NoError(t, f)
	o.ReplaceVault(mock_client.New())
	assert.NoError(t, v.ReconcileIssuer(t.Context()))
}

func TestDiscardedVaultRequestDeletesKey(t *testing.T) {
	c := mock_client.New()
	v := service_tester.New(t, service_tester.WithVault(c)).
		RegisterRoot(authority_tester.NewRoot())
	q, e := v.RequestAuthority(t.Context(), server_tester.VaultBody())
	assert.NoError(t, e)
	assert.NoError(t, v.DiscardAuthorityRequest(t.Context(), q.Name))
	assert.Count(t, 0, c.Vault.HeldKeys(gosecretdConstant.FixtureMount))
}

func TestSealedVaultLeavesRequestOpen(t *testing.T) {
	c := mock_client.New()
	root := authority_tester.NewRoot()
	v := service_tester.New(t, service_tester.WithVault(c)).RegisterRoot(root)
	q, e := v.RequestAuthority(t.Context(), server_tester.VaultBody())
	assert.NoError(t, e)
	signed := authority_tester.SignIntermediate(root, q.Text, nil)
	c.Failure = unavailable.Format("%s", "sealed")
	_, f := v.CompleteAuthority(t.Context(), q.Name, signed)
	assert.True(t, unavailable.Is(f))
	assert.True(
		t,
		unavailable.Is(v.DiscardAuthorityRequest(t.Context(), q.Name)),
	)
	open, g := v.AuthorityRequests(t.Context())
	assert.NoError(t, g)
	assert.Count(t, 1, open)
	assert.Count(t, 1, c.Vault.HeldKeys(gosecretdConstant.FixtureMount))
}

func TestSealedVaultOpensNoRequest(t *testing.T) {
	c := mock_client.New()
	c.Failure = unavailable.Format("%s", "sealed")
	v := service_tester.New(t, service_tester.WithVault(c)).
		RegisterRoot(authority_tester.NewRoot())
	_, e := v.RequestAuthority(t.Context(), server_tester.VaultBody())
	assert.True(t, unavailable.Is(e))
	open, f := v.AuthorityRequests(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 0, open)
}

func TestSealedVaultRequestOverRest(t *testing.T) {
	c := mock_client.New()
	c.Failure = unavailable.Format("%s", "sealed")
	s := base.New(t).WithVault(c)
	server_tester.New(t).PostRoot(
		s.GeneratedClient(),
		authority_tester.Armor(authority_tester.NewRoot()),
	)
	b := server_tester.VaultBody()
	r, e := s.GeneratedClient().PostAuthorityRequestWithResponse(
		t.Context(),
		client.PostAuthorityRequestJSONRequestBody{
			Name:            b.Name,
			CommonName:      b.CommonName,
			PermittedDomain: b.PermittedDomain,
		},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusServiceUnavailable, r.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestVaultRequestAfterVaultRemoved(t *testing.T) {
	root := authority_tester.NewRoot()
	first := base.New(t).WithVault(mock_client.New())
	server_tester.New(t).PostRoot(
		first.GeneratedClient(),
		authority_tester.Armor(root),
	)
	b := server_tester.VaultBody()
	opened, e := first.GeneratedClient().PostAuthorityRequestWithResponse(
		t.Context(),
		client.PostAuthorityRequestJSONRequestBody{
			Name:            b.Name,
			CommonName:      b.CommonName,
			PermittedDomain: b.PermittedDomain,
		},
	)
	assert.NoError(t, e)
	assert.FatalNotNil(t, opened.JSON200)
	second := base.New(t).Reopen(first.LitePath)
	c := second.GeneratedClient()
	refused, f := c.PostAuthorityRequestCertificateWithResponse(
		t.Context(),
		b.Name,
		client.CompletionBody{
			Certificate: authority_tester.SignIntermediate(
				root,
				opened.JSON200.Request,
				nil,
			),
		},
	)
	assert.NoError(t, f)
	assert.Integer(t, http.StatusInternalServerError, refused.StatusCode())
	assert.StringContains(t, "not configured", string(refused.Body))
	kept, g := c.DeleteAuthorityRequestWithResponse(t.Context(), b.Name)
	assert.NoError(t, g)
	assert.Integer(t, http.StatusInternalServerError, kept.StatusCode())
	assert.Count(t, 2, second.Reporter.Events())
}

func TestDaemonWithVaultLeavesNothingRunning(t *testing.T) {
	c := mock_client.New()
	s := base.New(t).WithVault(c)
	before := goleak.IgnoreCurrent()
	d := s.Daemon()
	workers := d.Workers()
	assert.Count(t, 4, workers)

	for _, w := range workers {
		w.Start(t.Context())
	}

	for _, w := range workers {
		w.Close()
	}

	d.Close()
	assert.Integer(t, 1, c.Closed)
	goleak.VerifyNone(t, before)
}

func TestOperationsOnVaultOutage(t *testing.T) {
	spec, e := server.GetSpec()
	assert.NoError(t, e)
	bodies := map[string]string{}
	outage_tester.New(t).Operations(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.NewVault(t, r, bodies)
		},
		spec,
		webConstant.OutageElsewhere,
		map[string]webConstant.OutageReach{
			"PostAuthorityRequestCertificate": webConstant.OutageReaches,
			"DeleteAuthorityRequest":          webConstant.OutageReaches,
		},
		map[string]string{"name": constant.FixtureClusterAuthority},
		bodies,
	)
}
