package unit

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"testing"
)

func TestCodeSigningRequestVerifiesForCodeSigning(t *testing.T) {
	v := service_tester.New(t).CodeChain()
	r, e := v.SignRequest(
		&server.SigningRequestBody{
			Authority: constant.FixtureCodeAuthority,
			Kind:      server.LeafKindCodeSigning,
			Request: authority_tester.NewSignerRequest(
				constant.FixtureSignerCommonName,
			),
		},
	)
	assert.FatalOnError(t, e)
	root, f := v.Authority(constant.RootAuthority)
	assert.FatalOnError(t, f)
	code, g := v.Authority(constant.FixtureCodeAuthority)
	assert.FatalOnError(t, g)
	leaf := text_armor.DecodeCertificate([]byte(r.Certificate))
	assert.FatalOnError(
		t,
		authority_tester.VerifyCodeSigning(
			certificate_authority.New(root.Material()),
			certificate_authority.New(code.Material()),
			leaf,
		),
	)
	assert.True(t, leaf.KeyUsage == x509.KeyUsageDigitalSignature)
}

func TestServerRequestUnderCodeAuthorityRefused(t *testing.T) {
	_, e := service_tester.New(t).CodeChain().SignRequest(
		&server.SigningRequestBody{
			Authority: constant.FixtureCodeAuthority,
			Kind:      server.LeafKindServer,
			Request: authority_tester.NewSigningRequest(
				constant.FixtureRequestHost,
			),
		},
	)
	assert.True(t, validation.Is(e))
}

func TestCodeSigningRequestNamingHostRefused(t *testing.T) {
	_, e := service_tester.New(t).CodeChain().SignRequest(
		&server.SigningRequestBody{
			Authority: constant.FixtureCodeAuthority,
			Kind:      server.LeafKindCodeSigning,
			Request: authority_tester.NewSigningRequest(
				constant.FixtureRequestHost,
			),
		},
	)
	assert.True(t, validation.Is(e))
}

func TestCodeAuthorityPermittedKindRoundTrip(t *testing.T) {
	v := service_tester.New(t).CodeChain()
	r, e := v.Authority(constant.FixtureCodeAuthority)
	assert.FatalOnError(t, e)
	k := convert.Authority(r).PermittedKind
	assert.FatalNotNil(t, k)
	assert.Count(t, 1, *k)
	assert.String(t, "code-signing", string((*k)[0]))
}

func TestServerLeafUnderCodeAuthorityFailsVerification(t *testing.T) {
	root := authority_tester.NewRoot()
	code := authority_tester.NewCode(root)
	leaf := authority_tester.NewLeaf(
		code,
		constant.FixtureCommonName,
		[]string{constant.FixtureCodeDomain},
	)
	assert.Error(t, authority_tester.Verify(root, code, leaf.Certificate))
}

func TestPermittedKindOnRootRefused(t *testing.T) {
	b := server_tester.RootBody()
	b.PermittedKind = &[]server.LeafKind{server.LeafKindServer}
	_, e := service_tester.New(t).Service().CreateAuthority(b)
	assert.True(t, validation.Is(e))
}

func TestIssuingAuthorityKindRefused(t *testing.T) {
	b := server_tester.LeafBody(
		constant.FixtureCommonName,
		[]string{constant.FixtureHost},
	)
	b.Kind = server.LeafKind(constant.KindRoot)
	_, _, e := service_tester.New(t).Chain().IssueCertificate(b)
	assert.True(t, validation.Is(e))
}
