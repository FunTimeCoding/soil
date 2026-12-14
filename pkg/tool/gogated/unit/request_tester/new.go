package request_tester

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
)

func New(
	requestIdentifier string,
	clientIdentifier string,
) *oauth2.Request {
	result := oauth2.NewRequest()
	result.ID = requestIdentifier
	result.Client = &oauth2.DefaultClient{ID: clientIdentifier}
	result.Session = token_session.Stub()

	return result
}
