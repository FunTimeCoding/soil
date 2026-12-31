package gocertificate

import "github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"

func newRequestSummary(v *client.AuthorityRequestResponse) *RequestSummary {
	return &RequestSummary{
		Name:            v.Name,
		CommonName:      v.CommonName,
		PermittedDomain: v.PermittedDomain,
		ValidYear:       v.ValidYear,
		Requested:       day(v.RequestedAt),
	}
}
