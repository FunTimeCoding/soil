package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/store_tester"
	"net/http"
	"testing"
	"time"
)

func TestAuthorityRequestOpen(t *testing.T) {
	v := service_tester.New(t).RegisterRoot(authority_tester.NewRoot())
	b := server_tester.RequestBody()
	b.PermittedAddress = &[]string{constant.FixtureAddress}
	b.PermittedKind = &[]server.LeafKind{server.LeafKindServer}
	_, e := v.RequestAuthority(t.Context(), b)
	assert.NoError(t, e)
	open, f := v.AuthorityRequests(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 1, open)
	assert.String(t, "cluster", open[0].Name)
	assert.String(t, "Example Issuing CA", open[0].CommonName)
	assert.String(t, *b.Request, open[0].Text)
	assert.Strings(t, []string{"example.org"}, open[0].PermittedDomain)
	assert.Strings(t, []string{"192.0.2.0/24"}, open[0].PermittedAddress)
	assert.Strings(t, []string{"server"}, open[0].PermittedKind)
	assert.Integer(t, 10, open[0].ValidYear)
	_, g := v.Authority(t.Context(), constant.FixtureClusterAuthority)
	assert.True(t, not_found.Is(g))
}

func TestUnusableAuthorityRequestRefused(t *testing.T) {
	v := service_tester.New(t).RegisterRoot(
		authority_tester.NewConstrainedRoot(
			authority_tester.NewDomainConstraint(),
		),
	)

	for name, change := range map[string]func(*server.AuthorityRequestBody){
		"no name":   func(b *server.AuthorityRequestBody) { b.Name = "" },
		"root name": func(b *server.AuthorityRequestBody) { b.Name = "root" },
		"no domain": func(b *server.AuthorityRequestBody) {
			b.PermittedDomain = nil
		},
		"garbage": func(b *server.AuthorityRequestBody) {
			b.Request = new("not a request")
		},
		"no common name": func(b *server.AuthorityRequestBody) {
			b.Request = new(authority_tester.NewSigningRequest(""))
		},
		"foreign domain": func(b *server.AuthorityRequestBody) {
			b.PermittedDomain = []string{"example.org", "example.net"}
		},
		"lookalike domain": func(b *server.AuthorityRequestBody) {
			b.PermittedDomain = []string{"badexample.org"}
		},
		"address": func(b *server.AuthorityRequestBody) {
			b.PermittedAddress = &[]string{constant.FixtureAddress}
		},
		"unknown kind": func(b *server.AuthorityRequestBody) {
			b.PermittedKind = &[]server.LeafKind{"root"}
		},
	} {
		t.Run(
			name,
			func(t *testing.T) {
				b := server_tester.RequestBody()
				change(b)
				_, e := v.RequestAuthority(t.Context(), b)
				assert.True(t, validation.Is(e))
				open, f := v.AuthorityRequests(t.Context())
				assert.NoError(t, f)
				assert.Count(t, 0, open)
			},
		)
	}
}

func TestAuthorityRequestWithinRoot(t *testing.T) {
	v := service_tester.New(t).RegisterRoot(
		authority_tester.NewConstrainedRoot(
			authority_tester.NewClusterConstraint(),
		),
	)
	b := server_tester.RequestBody()
	b.PermittedDomain = []string{"inner.example.org", "local"}
	b.PermittedAddress = &[]string{"192.0.2.128/25"}
	_, e := v.RequestAuthority(t.Context(), b)
	assert.NoError(t, e)
	b.Name = constant.FixtureCodeAuthority
	b.PermittedAddress = &[]string{"192.0.2.0/23"}
	_, f := v.RequestAuthority(t.Context(), b)
	assert.True(t, validation.Is(f))
}

func TestCreatedIntermediateOutsideRootRefused(t *testing.T) {
	v := service_tester.New(t).Service()
	b := server_tester.RootBody()
	b.PermittedDomain = &[]string{constant.FixtureDomain}
	_, e := v.CreateAuthority(t.Context(), b)
	assert.NoError(t, e)
	_, f := v.CreateAuthority(t.Context(), server_tester.ClusterBody())
	assert.True(t, validation.Is(f))
}

func TestAuthorityRequestWithoutRootMissing(t *testing.T) {
	_, e := service_tester.New(t).
		Service().
		RequestAuthority(t.Context(), server_tester.RequestBody())
	assert.True(t, not_found.Is(e))
}

func TestSecondAuthorityRequestConflicts(t *testing.T) {
	v := service_tester.New(t).RegisterRoot(authority_tester.NewRoot())
	_, e := v.RequestAuthority(t.Context(), server_tester.RequestBody())
	assert.NoError(t, e)
	_, f := v.RequestAuthority(t.Context(), server_tester.RequestBody())
	assert.True(t, conflict.Is(f))
	assert.NoError(
		t,
		v.DiscardAuthorityRequest(
			t.Context(),
			constant.FixtureClusterAuthority,
		),
	)
	_, g := v.RequestAuthority(t.Context(), server_tester.RequestBody())
	assert.NoError(t, g)
}

func TestDiscardedAuthorityRequestMissing(t *testing.T) {
	v := service_tester.New(t).RegisterRoot(authority_tester.NewRoot())
	assert.True(
		t,
		not_found.Is(
			v.DiscardAuthorityRequest(
				t.Context(),
				constant.FixtureClusterAuthority,
			),
		),
	)
	_, e := v.CompleteAuthority(
		t.Context(),
		constant.FixtureClusterAuthority,
		"",
	)
	assert.True(t, not_found.Is(e))
}

func TestCompletedAuthorityLiveWithoutKey(t *testing.T) {
	root := authority_tester.NewConstrainedRoot(
		authority_tester.NewDomainConstraint(),
	)
	v := service_tester.New(t).RegisterRoot(root)
	b := server_tester.RequestBody()
	_, e := v.RequestAuthority(t.Context(), b)
	assert.NoError(t, e)
	signed := authority_tester.SignIntermediate(root, *b.Request, nil)
	_, f := v.CompleteAuthority(t.Context(), b.Name, signed)
	assert.NoError(t, f)
	r, g := v.Authority(t.Context(), b.Name)
	assert.NoError(t, g)
	assert.String(t, "intermediate", r.Kind)
	assert.String(t, "root", r.Issuer)
	assert.String(t, "", r.Key)
	assert.String(t, signed, r.Certificate)
	open, h := v.AuthorityRequests(t.Context())
	assert.NoError(t, h)
	assert.Count(t, 0, open)
}

func TestUnfitCompletionRefused(t *testing.T) {
	root := authority_tester.NewRoot()
	v := service_tester.New(t).RegisterRoot(root)
	b := server_tester.RequestBody()
	_, e := v.RequestAuthority(t.Context(), b)
	assert.NoError(t, e)
	offered := map[string]authority_tester.RefusedRoot{
		"garbage": {Offered: "not a certificate", Reason: "not PEM-armored"},
		"other root": {
			Offered: authority_tester.SignIntermediate(
				authority_tester.NewRoot(),
				*b.Request,
				nil,
			),
			Reason: "not signed by the live root",
		},
		"other key": {
			Offered: authority_tester.SignIntermediate(
				root,
				*server_tester.RequestBody().Request,
				nil,
			),
			Reason: "another key",
		},
	}

	for name, c := range map[string]authority_tester.RefusedCompletion{
		"other name": {
			Change: func(r *issue_request.Request) {
				r.Name.CommonName = constant.FixtureImpostor
			},
			Reason: `names "impostor"`,
		},
		"leaf": {
			Change: func(r *issue_request.Request) {
				r.Kind = constant.KindServer
			},
			Reason: "not an intermediate",
		},
		"further authority": {
			Change: func(r *issue_request.Request) {
				r.Kind = constant.KindRoot
				r.Name = authority_tester.NewRootName()
				r.Name.CommonName = constant.FixtureIssuingCommonName
			},
			Reason: "not an intermediate",
		},
		"unconstrained": {
			Change: func(r *issue_request.Request) { r.Constraint = nil },
			Reason: "exactly the constraints",
		},
		"wider domain": {
			Change: func(r *issue_request.Request) {
				r.Constraint.PermittedDomain = append(
					r.Constraint.PermittedDomain,
					constant.FixtureLocalDomain,
				)
			},
			Reason: "exactly the constraints",
		},
		"other address": {
			Change: func(r *issue_request.Request) {
				r.Constraint.PermittedAddress = authority_tester.NewClusterConstraint().PermittedAddress
			},
			Reason: "exactly the constraints",
		},
		"other kind": {
			Change: func(r *issue_request.Request) {
				r.PermittedKind = []constant.CertificateKind{
					constant.KindCodeSigning,
				}
			},
			Reason: "exactly the leaf kinds",
		},
		"early": {
			Change: func(r *issue_request.Request) {
				r.Start = r.Start.AddDate(0, 0, 1)
			},
			Reason: "not valid now",
		},
		"expired": {
			Change: func(r *issue_request.Request) {
				r.Start = r.Start.AddDate(-11, 0, 0)
			},
			Reason: "not valid now",
		},
		"too long": {
			Change: func(r *issue_request.Request) { r.ValidYear = 11 },
			Reason: "longer than the 10 years",
		},
	} {
		offered[name] = authority_tester.RefusedRoot{
			Offered: authority_tester.SignIntermediate(
				root,
				*b.Request,
				c.Change,
			),
			Reason: c.Reason,
		}
	}

	for name, c := range offered {
		t.Run(
			name,
			func(t *testing.T) {
				_, f := v.CompleteAuthority(t.Context(), b.Name, c.Offered)
				assert.True(t, validation.Is(f))
				assert.StringContains(t, c.Reason, f.Error())
				_, g := v.Authority(t.Context(), b.Name)
				assert.True(t, not_found.Is(g))
				open, h := v.AuthorityRequests(t.Context())
				assert.NoError(t, h)
				assert.Count(t, 1, open)
			},
		)
	}
}

func TestCompletionFromFastClockAccepted(t *testing.T) {
	root := authority_tester.NewRoot()
	v := service_tester.New(t).RegisterRoot(root)
	b := server_tester.RequestBody()
	_, e := v.RequestAuthority(t.Context(), b)
	assert.NoError(t, e)
	_, f := v.CompleteAuthority(
		t.Context(),
		b.Name,
		authority_tester.SignIntermediate(
			root,
			*b.Request,
			func(r *issue_request.Request) {
				r.Start = r.Start.Add(10 * time.Minute)
			},
		),
	)
	assert.NoError(t, f)
}

func TestLiveAuthorityStandsUntilReplaced(t *testing.T) {
	v := service_tester.New(t).Chain()
	stored, e := v.Authority(t.Context(), constant.RootAuthority)
	assert.NoError(t, e)
	root := authority_tester.Restore(stored)
	first, f := v.Authority(t.Context(), constant.FixtureClusterAuthority)
	assert.NoError(t, f)
	b := server_tester.RequestBody()
	_, g := v.RequestAuthority(t.Context(), b)
	assert.NoError(t, g)
	waiting, h := v.Authority(t.Context(), b.Name)
	assert.NoError(t, h)
	assert.String(t, first.Serial, waiting.Serial)
	second, i := v.CompleteAuthority(
		t.Context(),
		b.Name,
		authority_tester.SignIntermediate(root, *b.Request, nil),
	)
	assert.NoError(t, i)
	live, j := v.Authority(t.Context(), b.Name)
	assert.NoError(t, j)
	assert.String(t, second.Serial, live.Serial)
	old, k := v.Certificate(t.Context(), first.Serial)
	assert.NoError(t, k)
	assert.FatalNotNil(t, old.Revoked)
	other, l := v.Authority(t.Context(), constant.RootAuthority)
	assert.NoError(t, l)
	assert.Nil(t, other.Revoked)
}

func TestStaleCompletionLeavesLiveAuthority(t *testing.T) {
	s := store_tester.NewStore(t)
	root := authority_tester.NewRoot()
	live := record.New(
		constant.KindIntermediate,
		constant.FixtureClusterAuthority,
		authority_tester.NewCluster(root).Material(),
	)
	s.MustCreate(t.Context(), *live)
	q := authority_request.Stub()
	q.Name = constant.FixtureClusterAuthority
	assert.NoError(t, s.CreateAuthorityRequest(t.Context(), *q))
	open, e := s.AuthorityRequest(t.Context(), q.Name)
	assert.NoError(t, e)
	assert.NoError(t, s.DiscardAuthorityRequest(t.Context(), q.Name))
	assert.NoError(t, s.CreateAuthorityRequest(t.Context(), *q))
	late := record.New(
		constant.KindIntermediate,
		constant.FixtureClusterAuthority,
		authority_tester.NewCluster(root).Material(),
	)
	assert.True(
		t,
		conflict.Is(
			s.CompleteAuthorityRequest(t.Context(), *open, *late, time.Now()),
		),
	)
	assert.String(t, live.Serial, s.MustAuthority(t.Context(), q.Name).Serial)
}

func TestAuthorityRequestOverRest(t *testing.T) {
	s := base.New(t)
	c := s.GeneratedClient()
	root := authority_tester.NewRoot()
	b := client.PostAuthorityRequestJSONRequestBody{
		Name: constant.FixtureClusterAuthority,
		Request: new(
			authority_tester.NewSigningRequest(
				constant.FixtureIssuingCommonName,
			),
		),
		PermittedDomain: []string{constant.FixtureDomain},
	}
	early, e := c.PostAuthorityRequestWithResponse(t.Context(), b)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusNotFound, early.StatusCode())
	server_tester.New(t).PostRoot(c, authority_tester.Armor(root))
	opened, f := c.PostAuthorityRequestWithResponse(t.Context(), b)
	assert.NoError(t, f)
	assert.FatalNotNil(t, opened.JSON200)
	again, g := c.PostAuthorityRequestWithResponse(t.Context(), b)
	assert.NoError(t, g)
	assert.Integer(t, http.StatusConflict, again.StatusCode())
	assert.StringContains(
		t,
		"Waiting for the root",
		s.Page(constant.AuthoritiesPath),
	)
	listed, h := c.GetAuthorityRequestsWithResponse(t.Context())
	assert.NoError(t, h)
	assert.FatalNotNil(t, listed.JSON200)
	assert.String(t, *b.Request, (*listed.JSON200)[0].Request)
	unfit, i := c.PostAuthorityRequestCertificateWithResponse(
		t.Context(),
		b.Name,
		client.CompletionBody{Certificate: authority_tester.Armor(root)},
	)
	assert.NoError(t, i)
	assert.Integer(t, http.StatusBadRequest, unfit.StatusCode())
	done, j := c.PostAuthorityRequestCertificateWithResponse(
		t.Context(),
		b.Name,
		client.CompletionBody{
			Certificate: authority_tester.SignIntermediate(
				root,
				*b.Request,
				nil,
			),
		},
	)
	assert.NoError(t, j)
	assert.FatalNotNil(t, done.JSON200)
	assert.String(t, "offline", string(done.JSON200.KeyPlace))
	twice, k := c.PostAuthorityRequestCertificateWithResponse(
		t.Context(),
		b.Name,
		client.CompletionBody{Certificate: "late"},
	)
	assert.NoError(t, k)
	assert.Integer(t, http.StatusNotFound, twice.StatusCode())
	assert.StringNotContains(
		t,
		"Waiting for the root",
		s.Page(constant.AuthoritiesPath),
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestDiscardedAuthorityRequestOverRest(t *testing.T) {
	s := base.New(t)
	c := s.GeneratedClient()
	server_tester.New(t).PostRoot(
		c,
		authority_tester.Armor(authority_tester.NewRoot()),
	)
	refused, e := c.PostAuthorityRequestWithResponse(
		t.Context(),
		client.PostAuthorityRequestJSONRequestBody{
			Name:            constant.FixtureClusterAuthority,
			PermittedDomain: []string{},
		},
	)
	assert.NoError(t, e)
	assert.Integer(t, http.StatusBadRequest, refused.StatusCode())
	_, f := c.PostAuthorityRequestWithResponse(
		t.Context(),
		client.PostAuthorityRequestJSONRequestBody{
			Name: constant.FixtureClusterAuthority,
			Request: new(
				authority_tester.NewSigningRequest(
					constant.FixtureIssuingCommonName,
				),
			),
			PermittedDomain: []string{constant.FixtureDomain},
		},
	)
	assert.NoError(t, f)
	gone, g := c.DeleteAuthorityRequestWithResponse(
		t.Context(),
		constant.FixtureClusterAuthority,
	)
	assert.NoError(t, g)
	assert.Integer(t, http.StatusNoContent, gone.StatusCode())
	missing, h := c.DeleteAuthorityRequestWithResponse(
		t.Context(),
		constant.FixtureClusterAuthority,
	)
	assert.NoError(t, h)
	assert.Integer(t, http.StatusNotFound, missing.StatusCode())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestAuthorityRequestThroughTools(t *testing.T) {
	s := base.New(t)
	root := authority_tester.NewRoot()
	tools := s.Tools()
	tools.MustCallTool(
		constant.RegisterRoot,
		map[string]any{
			constant.CertificateParameter: authority_tester.Armor(root),
		},
	)
	request := authority_tester.NewSigningRequest(
		constant.FixtureIssuingCommonName,
	)
	open := map[string]any{
		generativeConstant.ParameterName: constant.FixtureClusterAuthority,
		constant.RequestParameter:        request,
		constant.DomainParameter:         []string{constant.FixtureDomain},
	}
	tools.MustCallTool(constant.RequestAuthority, open)
	assert.StringContains(
		t,
		"Example Issuing CA",
		tools.MustCallTool(constant.ListAuthorityRequests, map[string]any{}),
	)
	name := map[string]any{
		generativeConstant.ParameterName: constant.FixtureClusterAuthority,
	}
	tools.MustCallTool(constant.DiscardAuthorityRequest, name)
	assert.StringContains(
		t,
		"not found",
		tools.MustCallToolError(constant.DiscardAuthorityRequest, name),
	)
	tools.MustCallTool(constant.RequestAuthority, open)
	assert.StringContains(
		t,
		`"kind": "intermediate"`,
		tools.MustCallTool(
			constant.CompleteAuthority,
			map[string]any{
				generativeConstant.ParameterName: constant.FixtureClusterAuthority,
				constant.CertificateParameter: authority_tester.SignIntermediate(
					root,
					request,
					nil,
				),
			},
		),
	)
}
