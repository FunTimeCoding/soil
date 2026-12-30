package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/publish_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"net/http"
	"testing"
	"time"
)

func TestRegisteredRootStoredWithoutKey(t *testing.T) {
	root := authority_tester.NewRoot()
	v := service_tester.New(t).RegisterRoot(root)
	r, e := v.Authority(t.Context(), constant.RootAuthority)
	assert.NoError(t, e)
	assert.String(t, "", r.Key)
	assert.String(t, "root", r.Kind)
	assert.String(t, authority_tester.Armor(root), r.Certificate)
}

func TestRegisteredRootSignsNothing(t *testing.T) {
	v := service_tester.New(t).RegisterRoot(authority_tester.NewRoot())
	_, e := v.CreateAuthority(t.Context(), server_tester.ClusterBody())
	assert.True(t, validation.Is(e))
	body := server_tester.LeafBody(
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	body.Authority = constant.RootAuthority
	_, _, f := v.IssueCertificate(t.Context(), body)
	assert.True(t, validation.Is(f))
	_, g := v.SignRequest(
		t.Context(),
		&server.SigningRequestBody{
			Authority: constant.RootAuthority,
			Kind:      server.LeafKindServer,
			Request: authority_tester.NewSigningRequest(
				constant.FixtureRequestHost,
			),
		},
	)
	assert.True(t, validation.Is(g))
	_, h := v.RevocationList(t.Context(), constant.RootAuthority)
	assert.True(t, validation.Is(h))
}

func TestUnusableRootRefused(t *testing.T) {
	root := authority_tester.NewRoot()
	cluster := authority_tester.NewCluster(root)
	armored := authority_tester.Armor(root)
	key := string(text_armor.MarshalKey(root.Material().Key))
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)

	for name, c := range map[string]authority_tester.RefusedRoot{
		"garbage": {Offered: "not a certificate", Reason: "not PEM-armored"},
		"key":     {Offered: key, Reason: "holds a PRIVATE KEY block"},
		"key first": {
			Offered: join.Empty(key, armored),
			Reason:  "holds a PRIVATE KEY block",
		},
		"key behind": {
			Offered: join.Empty(armored, key),
			Reason:  "send it alone",
		},
		"leaf": {
			Offered: string(
				text_armor.MarshalCertificate(leaf.Certificate),
			),
			Reason: "not an authority",
		},
		"intermediate": {
			Offered: authority_tester.Armor(cluster),
			Reason:  "issued by another",
		},
		"forged": {
			Offered: authority_tester.Armor(authority_tester.NewForgedRoot()),
			Reason:  "root signature",
		},
	} {
		t.Run(
			name,
			func(t *testing.T) {
				v := service_tester.New(t).Service()
				_, e := v.RegisterRoot(
					t.Context(),
					&server.RootBody{Certificate: c.Offered},
				)
				assert.True(t, validation.Is(e))
				assert.StringContains(t, c.Reason, e.Error())
				_, f := v.Authority(t.Context(), constant.RootAuthority)
				assert.True(t, not_found.Is(f))
			},
		)
	}
}

func TestRootOutsideValidityRefused(t *testing.T) {
	root := authority_tester.NewRoot()

	for name, year := range map[string]int{"expired": 21, "early": -1} {
		t.Run(
			name,
			func(t *testing.T) {
				v := service_tester.New(
					t,
					service_tester.WithClock(
						func() time.Time {
							return time.Now().AddDate(year, 0, 0)
						},
					),
				).
					Service()
				_, e := v.RegisterRoot(
					t.Context(),
					&server.RootBody{Certificate: authority_tester.Armor(root)},
				)
				assert.True(t, validation.Is(e))
			},
		)
	}
}

func TestSecondRegisteredRootConflicts(t *testing.T) {
	v := service_tester.New(t).RegisterRoot(authority_tester.NewRoot())
	_, e := v.RegisterRoot(
		t.Context(),
		&server.RootBody{
			Certificate: authority_tester.Armor(authority_tester.NewRoot()),
		},
	)
	assert.True(t, conflict.Is(e))
}

func TestRegisteredRootReplacedAfterRevocation(t *testing.T) {
	first := authority_tester.NewRoot()
	v := service_tester.New(t).RegisterRoot(first)
	r, e := v.Authority(t.Context(), constant.RootAuthority)
	assert.NoError(t, e)
	_, f := v.Revoke(t.Context(), r.Serial)
	assert.NoError(t, f)
	_, g := v.RegisterRoot(
		t.Context(),
		&server.RootBody{Certificate: authority_tester.Armor(first)},
	)
	assert.True(t, conflict.Is(g))
	_, h := v.RegisterRoot(
		t.Context(),
		&server.RootBody{
			Certificate: authority_tester.Armor(authority_tester.NewRoot()),
		},
	)
	assert.NoError(t, h)
}

func TestRegisteredRootPublishedWithoutKeyFile(t *testing.T) {
	o := publish_tester.New(t)
	_, e := o.Service.RegisterRoot(
		t.Context(),
		&server.RootBody{
			Certificate: authority_tester.Armor(authority_tester.NewRoot()),
		},
	)
	assert.NoError(t, e)
	o.Publish()
	assert.Strings(
		t,
		[]string{"certificate/root/certificate.pem"},
		publish_tester.Paths(o.Forge.Commits()[0].Actions),
	)
}

func TestRegisteredRootOverRest(t *testing.T) {
	s := base.New(t)
	c := s.GeneratedClient()
	o := server_tester.New(t)
	refused := o.PostRoot(c, "not a certificate")
	assert.Integer(t, http.StatusBadRequest, refused.StatusCode())
	root := authority_tester.Armor(authority_tester.NewRoot())
	created := o.PostRoot(c, root)
	assert.FatalNotNil(t, created.JSON200)
	assert.String(t, "offline", string(created.JSON200.KeyPlace))
	again := o.PostRoot(c, root)
	assert.Integer(t, http.StatusConflict, again.StatusCode())
	list, e := c.GetRevocationListWithResponse(
		t.Context(),
		&client.GetRevocationListParams{Authority: constant.RootAuthority},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusBadRequest, list.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestCreatedAuthorityKeyHeldOverRest(t *testing.T) {
	r := server_tester.New(t).PostAuthority(
		base.New(t).GeneratedClient(),
		server_tester.RootBody(),
	)
	assert.FatalNotNil(t, r.JSON200)
	assert.String(t, "held", string(r.JSON200.KeyPlace))
}

func TestRegisteredRootThroughTools(t *testing.T) {
	s := base.New(t)
	assert.StringContains(
		t,
		`"keyPlace": "offline"`,
		s.Tools().MustCallTool(
			constant.RegisterRoot,
			map[string]any{
				constant.CertificateParameter: authority_tester.Armor(
					authority_tester.NewRoot(),
				),
			},
		),
	)
	assert.StringContains(t, "offline", s.Page(constant.AuthoritiesPath))
}

func TestCreatedAuthorityPageKeyHeld(t *testing.T) {
	s := base.New(t)
	s.CreateRoot()
	page := s.Page(constant.AuthoritiesPath)
	assert.StringContains(t, ">held<", page)
	assert.StringNotContains(t, "offline", page)
}
