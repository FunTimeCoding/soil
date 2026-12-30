package certificate_authority

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"slices"
)

func (a *Authority) CheckCompletion(
	c *x509.Certificate,
	q *x509.CertificateRequest,
	r *issue_request.Request,
) error {
	if e := c.CheckSignatureFrom(a.material.Certificate); e != nil {
		return validation.New(constant.CompletionForeign, e)
	}

	if !sameKey(c.PublicKey, q.PublicKey) {
		return validation.New(constant.CompletionOtherKey)
	}

	if c.Subject.CommonName != r.Name.CommonName {
		return validation.New(
			constant.CompletionOtherName,
			c.Subject.CommonName,
			r.Name.CommonName,
		)
	}

	if !c.IsCA || !c.MaxPathLenZero || c.KeyUsage&x509.KeyUsageCertSign == 0 {
		return validation.New(constant.CompletionNoAuthority)
	}

	if !r.Constraint.Matches(c) {
		return validation.New(constant.CompletionOtherConstraint)
	}

	if !slices.Equal(c.ExtKeyUsage, usage(r.PermittedKind)) ||
		len(c.UnknownExtKeyUsage) > 0 {
		return validation.New(constant.CompletionOtherKind)
	}

	if r.Start.Before(c.NotBefore) || r.Start.After(c.NotAfter) {
		return validation.New(constant.CompletionNotValidNow)
	}

	if c.NotAfter.After(
		r.Start.AddDate(r.ValidYear, 0, 0).Add(constant.ClockSkew),
	) {
		return validation.New(constant.CompletionTooLong, r.ValidYear)
	}

	return nil
}
