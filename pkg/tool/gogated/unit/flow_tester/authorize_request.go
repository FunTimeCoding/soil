package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (o *Tester) authorizeRequest(
	clientIdentifier string,
	redirectLocator string,
	scope string,
	state string,
	challenge string,
) *request.Request {
	return o.Target("/authorize").
		WithParameter("response_type", constant.ResponseCode).
		WithParameter("client_id", clientIdentifier).
		WithParameter("redirect_uri", redirectLocator).
		WithParameter(webConstant.ScopeField, scope).
		WithParameter(constant.StateParameter, state).
		WithParameter("code_challenge", challenge).
		WithParameter("code_challenge_method", constant.ChallengeMethodS256)
}
