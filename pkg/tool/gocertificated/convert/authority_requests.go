package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
)

func AuthorityRequests(v []authority_request.Request) []server.AuthorityRequestResponse {
	result := make([]server.AuthorityRequestResponse, 0, len(v))

	for _, r := range v {
		result = append(result, *AuthorityRequest(&r))
	}

	return result
}
