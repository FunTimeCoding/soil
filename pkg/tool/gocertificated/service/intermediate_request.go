package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
	"time"
)

func intermediateRequest(
	q *authority_request.Request,
	start time.Time,
) (*issue_request.Request, error) {
	c, e := name_constraint.Parse(q.PermittedDomain, q.PermittedAddress)

	if e != nil {
		return nil, e
	}

	return issue_request.NewIntermediate(
		q.CommonName,
		c,
		q.PermittedKind,
		q.ValidYear,
		start,
	), nil
}
