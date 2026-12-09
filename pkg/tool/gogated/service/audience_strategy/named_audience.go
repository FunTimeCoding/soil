package audience_strategy

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/ory/fosite"
)

func namedAudience(q fosite.Requester) fosite.Requester {
	a, okay := q.(fosite.AccessRequester)

	if !okay || !a.GetGrantTypes().ExactOne(constant.GrantRefreshToken) {
		return q
	}

	audience := fosite.GetAudiences(q.GetRequestForm())

	if len(audience) == 0 {
		return q
	}

	result, copied := q.Sanitize(nil).(*fosite.Request)

	if !copied {
		return q
	}

	result.GrantedAudience = audience

	return result
}
