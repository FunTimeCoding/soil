package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
)

func AuthorityRequest(r *authority_request.Request) *server.AuthorityRequestResponse {
	result := &server.AuthorityRequestResponse{
		Name:            r.Name,
		CommonName:      r.CommonName,
		Request:         r.Text,
		PermittedDomain: r.PermittedDomain,
		ValidYear:       r.ValidYear,
		RequestedAt:     r.Created,
	}

	if len(r.PermittedAddress) > 0 {
		result.PermittedAddress = &r.PermittedAddress
	}

	if len(r.PermittedKind) > 0 {
		result.PermittedKind = new(TextLeafKind(r.PermittedKind))
	}

	return result
}
