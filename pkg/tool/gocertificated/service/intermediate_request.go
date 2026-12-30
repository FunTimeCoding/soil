package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"time"
)

func intermediateRequest(
	q *authority_request.Request,
	start time.Time,
) (*issue_request.Request, error) {
	c, e := constraint(q.PermittedDomain, q.PermittedAddress)

	if e != nil {
		return nil, e
	}

	result := issue_request.New()
	result.Kind = constant.KindIntermediate
	result.Name = distinguished_name.New()
	result.Name.CommonName = q.CommonName
	result.Constraint = c
	result.Start = start
	result.ValidYear = q.ValidYear

	for _, k := range q.PermittedKind {
		result.PermittedKind = append(
			result.PermittedKind,
			constant.CertificateKind(k),
		)
	}

	return result, nil
}
