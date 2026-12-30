package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/openbao/unit/openbao_server"
	"github.com/funtimecoding/soil/pkg/openbao/unit/openbao_tester"
	"testing"
)

func TestGeneratedRequestCarriesKey(t *testing.T) {
	s := openbao_server.New(t)
	r, e := openbao_tester.New(t, s, "alfa-jwt").GenerateRequest(
		t.Context(),
		"mount",
		"alfa",
	)
	assert.NoError(t, e)
	assert.String(t, "alfa-request", r.Text)
	assert.String(t, "alfa-key", r.Key)
	assert.Any(t, "alfa", s.Written()[constant.CommonNameField])
	assert.Any(t, "ec", s.Written()[constant.KeyTypeField])
}

func TestTakenCertificateNamesIssuerKey(t *testing.T) {
	s := openbao_server.New(t)
	i, e := openbao_tester.New(t, s, "alfa-jwt").PutCertificate(
		t.Context(),
		"mount",
		"alfa-certificate",
	)
	assert.NoError(t, e)
	assert.String(t, "alfa-issuer", i.Identifier)
	assert.String(t, "alfa-key", i.Key)
	assert.Any(t, "alfa-certificate", s.Written()[constant.CertificateField])
}

func TestIssuersReadWithKeyAndCertificate(t *testing.T) {
	v, e := openbao_tester.New(
		t,
		openbao_server.New(t),
		"alfa-jwt",
	).Issuers(t.Context(), "mount")
	assert.NoError(t, e)
	assert.Count(t, 2, v)
	assert.String(t, "alfa-issuer", v[0].Identifier)
	assert.String(t, "alfa-key", v[0].Key)
	assert.String(t, "alfa-certificate", v[0].Certificate)
	assert.String(t, "", v[1].Key)
}

func TestDefaultIssuerReadAndSet(t *testing.T) {
	s := openbao_server.New(t)
	c := openbao_tester.New(t, s, "alfa-jwt")
	i, e := c.DefaultIssuer(t.Context(), "mount")
	assert.NoError(t, e)
	assert.String(t, "bravo-issuer", i)
	assert.NoError(t, c.SetDefaultIssuer(t.Context(), "mount", "alfa-issuer"))
	assert.Any(t, "alfa-issuer", s.Written()[constant.DefaultField])
}

func TestDefaultIssuerOfMissingMountIsNotFound(t *testing.T) {
	_, e := openbao_tester.New(
		t,
		openbao_server.New(t),
		"alfa-jwt",
	).DefaultIssuer(t.Context(), "mount/absent")
	assert.True(t, not_found.Is(e))
}

func TestDeletedKeyNamed(t *testing.T) {
	s := openbao_server.New(t)
	assert.NoError(
		t,
		openbao_tester.New(t, s, "alfa-jwt").DeleteKey(
			t.Context(),
			"mount",
			"alfa-key",
		),
	)
	assert.Strings(t, []string{"key/alfa-key"}, s.Deleted())
}
