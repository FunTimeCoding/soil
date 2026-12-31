package gocertificate

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
	"time"
)

func signedCertificate(
	root *certificate_authority.Authority,
	q *client.AuthorityRequestResponse,
	now time.Time,
) (*x509.Certificate, error) {
	signing, e := text_armor.DecodeSigningRequest([]byte(q.Request))

	if e != nil {
		return nil, e
	}

	var address []string

	if q.PermittedAddress != nil {
		address = *q.PermittedAddress
	}

	constraint, f := name_constraint.Parse(q.PermittedDomain, address)

	if f != nil {
		return nil, f
	}

	if g := root.CheckConstraint(constraint); g != nil {
		return nil, g
	}

	var kind []string

	if q.PermittedKind != nil {
		for _, k := range *q.PermittedKind {
			kind = append(kind, string(k))
		}
	}

	r := issue_request.NewIntermediate(
		signing.Subject.CommonName,
		constraint,
		kind,
		q.ValidYear,
		now,
	)
	result, h := root.Sign(r, signing.PublicKey)

	if h != nil {
		return nil, h
	}

	return result, root.CheckCompletion(result, signing, r)
}
