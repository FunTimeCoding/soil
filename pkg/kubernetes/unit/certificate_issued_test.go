package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/certificate"
	"testing"
)

func TestCertificateIssuedWhenReadyAndSettled(t *testing.T) {
	assert.True(
		t,
		certificate.Certificate{
			Name:      "alfa-tls",
			Namespace: "alfa",
			Ready:     true,
		}.Issued(),
	)
}

func TestCertificateNotIssuedWhileRenewalPending(t *testing.T) {
	assert.False(
		t,
		certificate.Certificate{
			Name:      "alfa-tls",
			Namespace: "alfa",
			Ready:     true,
			Issuing:   true,
		}.Issued(),
	)
}

func TestCertificateNotIssuedWhenNotReady(t *testing.T) {
	assert.False(
		t,
		certificate.Certificate{Name: "alfa-tls", Namespace: "alfa"}.Issued(),
	)
}
