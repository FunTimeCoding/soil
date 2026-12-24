package unit

import (
	"crypto/x509"
	"encoding/pem"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/store_tester"
	"testing"
	"time"
)

func TestRootIsSelfSignedAuthority(t *testing.T) {
	c := authority_tester.NewRoot().Material().Certificate
	assert.True(t, c.IsCA)
	assert.String(t, c.Subject.String(), c.Issuer.String())
	assert.String(t, "Example Root CA", c.Subject.CommonName)
}

func TestIntermediateInheritsIssuerOrganization(t *testing.T) {
	c := authority_tester.NewCluster(authority_tester.NewRoot()).Material().Certificate
	assert.String(t, "Example", c.Subject.Organization[0])
	assert.String(t, "XX", c.Subject.Country[0])
}

func TestIntermediateForbidsFurtherAuthority(t *testing.T) {
	c := authority_tester.NewCluster(authority_tester.NewRoot()).Material().Certificate
	assert.True(t, c.IsCA)
	assert.True(t, c.MaxPathLenZero)
	assert.Integer(t, 0, c.MaxPathLen)
}

func TestPermittedDomainVerifies(t *testing.T) {
	root := authority_tester.NewRoot()
	cluster := authority_tester.NewCluster(root)
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	assert.NoError(t, authority_tester.Verify(root, cluster, leaf.Certificate))
}

func TestPermittedLocalDomainVerifies(t *testing.T) {
	root := authority_tester.NewRoot()
	cluster := authority_tester.NewCluster(root)
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureCommonName,
		[]string{constant.FixtureLocalHost},
	)
	assert.NoError(t, authority_tester.Verify(root, cluster, leaf.Certificate))
}

func TestForeignDomainFailsVerification(t *testing.T) {
	root := authority_tester.NewRoot()
	cluster := authority_tester.NewCluster(root)
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureImpostor,
		[]string{constant.FixtureForeignDomain},
	)
	assert.Error(t, authority_tester.Verify(root, cluster, leaf.Certificate))
}

func TestForeignAddressFailsVerification(t *testing.T) {
	root := authority_tester.NewRoot()
	cluster := authority_tester.NewCluster(root)
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureImpostor,
		[]string{constant.FixtureForeignHost},
	)
	assert.Error(t, authority_tester.Verify(root, cluster, leaf.Certificate))
}

func TestPermittedAddressVerifies(t *testing.T) {
	root := authority_tester.NewRoot()
	cluster := authority_tester.NewCluster(root)
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureCommonName,
		[]string{constant.FixturePermittedHost},
	)
	assert.NoError(t, authority_tester.Verify(root, cluster, leaf.Certificate))
}

func TestCertificateSurvivesArmorRoundTrip(t *testing.T) {
	c := authority_tester.NewRoot().Material().Certificate
	assert.String(
		t,
		c.Subject.CommonName,
		text_armor.DecodeCertificate(text_armor.MarshalCertificate(c)).Subject.CommonName,
	)
}

func TestKeySignsAfterArmorRoundTrip(t *testing.T) {
	m := authority_tester.NewRoot().Material()
	restored := certificate_authority.New(
		material.New(
			text_armor.DecodeCertificate(
				text_armor.MarshalCertificate(m.Certificate),
			),
			text_armor.DecodeKey(text_armor.MarshalKey(m.Key)),
		),
	)
	cluster := authority_tester.NewCluster(restored)
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	assert.NoError(
		t,
		authority_tester.Verify(restored, cluster, leaf.Certificate),
	)
}

func TestIntermediateInheritsRootUnderService(t *testing.T) {
	cluster, e := service_tester.New(t).Chain().Authority(
		t.Context(),
		constant.FixtureClusterAuthority,
	)
	assert.NoError(t, e)
	c := cluster.Material().Certificate
	assert.String(t, "Example Root CA", c.Issuer.CommonName)
}

func TestIntermediateWithoutPermittedDomainRefused(t *testing.T) {
	v := service_tester.New(t).Chain()
	b := server_tester.CodeBody()
	b.PermittedDomain = nil
	_, e := v.CreateAuthority(t.Context(), b)
	assert.True(t, validation.Is(e))
	_, f := v.Authority(t.Context(), constant.FixtureCodeAuthority)
	assert.True(t, not_found.Is(f))
}

func TestSecondRootConflicts(t *testing.T) {
	_, e := service_tester.New(t).Chain().CreateAuthority(
		t.Context(),
		server_tester.RootBody(),
	)
	assert.True(t, conflict.Is(e))
}

func TestIssuedLeafVerifiesAgainstChain(t *testing.T) {
	v := service_tester.New(t).Chain()
	r, key, e := v.IssueCertificate(
		t.Context(),
		server_tester.LeafBody(
			constant.FixtureCommonName,
			[]string{constant.FixtureHost},
		),
	)
	assert.NoError(t, e)
	assert.StringContains(t, "PRIVATE KEY", key)
	root, cluster := service_tester.ChainAuthorities(t.Context(), v)
	assert.NoError(
		t,
		authority_tester.Verify(
			root,
			cluster,
			text_armor.DecodeCertificate([]byte(r.Certificate)),
		),
	)
}

func TestIssuedLeafKeyIsNotStored(t *testing.T) {
	v := service_tester.New(t).Chain()
	r, _, e := v.IssueCertificate(
		t.Context(),
		server_tester.LeafBody(
			constant.FixtureCommonName,
			[]string{constant.FixtureHost},
		),
	)
	assert.NoError(t, e)
	stored, f := v.Certificate(t.Context(), r.Serial)
	assert.NoError(t, f)
	assert.String(t, "", stored.Key)
}

func TestForeignNameStillFailsThroughService(t *testing.T) {
	v := service_tester.New(t).Chain()
	r, _, e := v.IssueCertificate(
		t.Context(),
		server_tester.LeafBody(
			constant.FixtureImpostor,
			[]string{constant.FixtureForeignDomain},
		),
	)
	assert.NoError(t, e)
	root, cluster := service_tester.ChainAuthorities(t.Context(), v)
	assert.Error(
		t,
		authority_tester.Verify(
			root,
			cluster,
			text_armor.DecodeCertificate([]byte(r.Certificate)),
		),
	)
}

func TestSignedRequestVerifiesAndStoresNoKey(t *testing.T) {
	v := service_tester.New(t).Chain()
	r, e := v.SignRequest(
		t.Context(),
		&server.SigningRequestBody{
			Authority: constant.FixtureClusterAuthority,
			Kind:      server.LeafKind(constant.KindServer),
			Request: authority_tester.NewSigningRequest(
				constant.FixtureRequestHost,
			),
		},
	)
	assert.NoError(t, e)
	assert.String(t, "", r.Key)
	root, cluster := service_tester.ChainAuthorities(t.Context(), v)
	assert.NoError(
		t,
		authority_tester.Verify(
			root,
			cluster,
			text_armor.DecodeCertificate([]byte(r.Certificate)),
		),
	)
}

func TestRevocationListCarriesRevokedSerial(t *testing.T) {
	v := service_tester.New(t).Chain()
	r, _, e := v.IssueCertificate(
		t.Context(),
		server_tester.LeafBody(
			constant.FixtureCommonName,
			[]string{constant.FixtureHost},
		),
	)
	assert.NoError(t, e)
	revoked, h := v.Revoke(t.Context(), r.Serial)
	assert.NoError(t, h)
	assert.NotNil(t, revoked)
	b, f := v.RevocationList(t.Context(), constant.FixtureClusterAuthority)
	assert.NoError(t, f)
	block, _ := pem.Decode(b)
	list, g := x509.ParseRevocationList(block.Bytes)
	assert.NoError(t, g)
	assert.Integer(t, 1, len(list.RevokedCertificateEntries))
	assert.String(
		t,
		r.Serial,
		list.RevokedCertificateEntries[0].SerialNumber.Text(constant.SerialBase),
	)
}

func TestAuthorityRoundTripKeepsSigningKey(t *testing.T) {
	s := store_tester.NewStore(t)
	root := authority_tester.NewRoot()
	s.MustCreate(
		t.Context(),
		*record.New(constant.KindRoot, constant.RootAuthority, root.Material()),
	)
	restored := certificate_authority.New(
		s.MustAuthority(t.Context(), constant.RootAuthority).Material(),
	)
	cluster := authority_tester.NewCluster(restored)
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	assert.NoError(
		t,
		authority_tester.Verify(restored, cluster, leaf.Certificate),
	)
}

func TestMissingAuthorityIsNotFound(t *testing.T) {
	s := store_tester.NewStore(t)
	_, e := s.Authority(t.Context(), constant.RootAuthority)
	assert.True(t, not_found.Is(e))
}

func TestLeafKeyIsNotRetained(t *testing.T) {
	cluster := authority_tester.NewCluster(authority_tester.NewRoot())
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	r := record.New(constant.KindServer, "", leaf)
	assert.String(t, "", r.Key)
}

func TestAuthorityKeyIsRetained(t *testing.T) {
	r := record.New(
		constant.KindRoot,
		constant.RootAuthority,
		authority_tester.NewRoot().Material(),
	)
	assert.StringContains(t, "PRIVATE KEY", r.Key)
}

func TestRevokedAuthorityStopsResolving(t *testing.T) {
	s := store_tester.NewStore(t)
	r := record.New(
		constant.KindRoot,
		constant.RootAuthority,
		authority_tester.NewRoot().Material(),
	)
	s.MustCreate(t.Context(), *r)
	errors.Panic(s.Revoke(t.Context(), r.Serial, time.Now()))
	_, e := s.Authority(t.Context(), constant.RootAuthority)
	assert.True(t, not_found.Is(e))
}

func TestExpiringFindsOnlyPastHorizon(t *testing.T) {
	s := store_tester.NewStore(t)
	cluster := authority_tester.NewCluster(authority_tester.NewRoot())
	leaf := authority_tester.NewLeaf(
		cluster,
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	s.MustCreate(t.Context(), *record.New(constant.KindServer, "", leaf))
	near, e := s.Expiring(t.Context(), time.Now().AddDate(0, 1, 0))
	errors.Panic(e)
	assert.Integer(t, 0, len(near))
	far, f := s.Expiring(t.Context(), time.Now().AddDate(2, 0, 0))
	errors.Panic(f)
	assert.Integer(t, 1, len(far))
}
