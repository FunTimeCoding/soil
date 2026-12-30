package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"testing"
	"time"
)

func TestConstrainedRootPermittedDomainVerifies(t *testing.T) {
	root := authority_tester.NewConstrainedRoot(
		authority_tester.NewDomainConstraint(),
	)
	assert.NoError(t, authority_tester.VerifyDirect(root, constant.FixtureHost))
}

func TestConstrainedRootForeignDomainFailsVerification(t *testing.T) {
	root := authority_tester.NewConstrainedRoot(
		authority_tester.NewDomainConstraint(),
	)
	assert.Error(
		t,
		authority_tester.VerifyDirect(root, constant.FixtureForeignDomain),
	)
}

func TestConstrainedRootAddressFailsVerification(t *testing.T) {
	root := authority_tester.NewConstrainedRoot(
		authority_tester.NewDomainConstraint(),
	)
	assert.Error(
		t,
		authority_tester.VerifyDirect(root, constant.FixtureForeignHost),
	)
	assert.Error(
		t,
		authority_tester.VerifyDirect(root, constant.FixtureForeignLongHost),
	)
}

func TestConstrainedRootPermittedAddressVerifies(t *testing.T) {
	root := authority_tester.NewConstrainedRoot(
		authority_tester.NewClusterConstraint(),
	)
	assert.NoError(
		t,
		authority_tester.VerifyDirect(root, constant.FixturePermittedHost),
	)
	assert.Error(
		t,
		authority_tester.VerifyDirect(root, constant.FixtureForeignHost),
	)
	assert.Error(
		t,
		authority_tester.VerifyDirect(root, constant.FixtureForeignLongHost),
	)
}

func TestConstrainedRootChainVerifies(t *testing.T) {
	root := authority_tester.NewConstrainedRoot(
		authority_tester.NewClusterConstraint(),
	)
	cluster := authority_tester.NewCluster(root)
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	assert.NoError(t, authority_tester.Verify(root, cluster, leaf.Certificate))
}

func TestUnconstrainedRootVerifiesAnyName(t *testing.T) {
	root := authority_tester.NewRoot()
	c := root.Material().Certificate
	assert.Count(t, 0, c.PermittedDNSDomains)
	assert.Count(t, 0, c.ExcludedIPRanges)
	assert.Count(t, 0, c.ExcludedEmailAddresses)
	assert.NoError(
		t,
		authority_tester.VerifyDirect(root, constant.FixtureForeignDomain),
	)
}

func TestIntermediateWithoutPermittedAddressLeavesAddressOpen(t *testing.T) {
	root := authority_tester.NewRoot()
	r := issue_request.New()
	r.Kind = constant.KindIntermediate
	r.Name = authority_tester.NewRootName()
	r.Name.CommonName = constant.FixtureIssuingCommonName
	r.Constraint = authority_tester.NewDomainConstraint()
	r.Start = time.Now()
	r.ValidYear = constant.IntermediateValidityYear
	m, e := root.Issue(r)
	assert.NoError(t, e)
	host := certificate_authority.New(m)
	leaf := authority_tester.NewLeaf(
		host,
		constant.FixtureCommonName,
		[]string{constant.FixtureForeignHost},
	)
	assert.NoError(t, authority_tester.Verify(root, host, leaf.Certificate))
}

func TestRootPermittedDomainThroughService(t *testing.T) {
	v := service_tester.New(t).Service()
	b := server_tester.RootBody()
	b.PermittedDomain = &[]string{constant.FixtureDomain}
	r, e := v.CreateAuthority(t.Context(), b)
	assert.NoError(t, e)
	root := certificate_authority.New(r.Material())
	assert.NoError(t, authority_tester.VerifyDirect(root, constant.FixtureHost))
	assert.Error(
		t,
		authority_tester.VerifyDirect(root, constant.FixtureForeignDomain),
	)
	assert.Error(
		t,
		authority_tester.VerifyDirect(root, constant.FixtureForeignHost),
	)
}

func TestRootPermittedAddressAloneRefused(t *testing.T) {
	v := service_tester.New(t).Service()
	b := server_tester.RootBody()
	b.PermittedAddress = &[]string{constant.FixtureAddress}
	_, e := v.CreateAuthority(t.Context(), b)
	assert.True(t, validation.Is(e))
	_, f := v.Authority(t.Context(), constant.RootAuthority)
	assert.True(t, not_found.Is(f))
}
