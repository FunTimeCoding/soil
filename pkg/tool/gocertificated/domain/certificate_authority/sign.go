package certificate_authority

import (
	"crypto"
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/issuance_policy"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
)

func (a *Authority) Sign(
	r *issue_request.Request,
	public crypto.PublicKey,
) (*x509.Certificate, error) {
	p := issuance_policy.New(r.Kind)
	p.Inherit(r.Name, distinguished_name.Import(a.material.Certificate.Subject))

	if e := p.Validate(r.Name); e != nil {
		return nil, e
	}

	return newCertificate(
		newTemplate(r),
		a.material.Certificate,
		public,
		a.material.Key,
	), nil
}
