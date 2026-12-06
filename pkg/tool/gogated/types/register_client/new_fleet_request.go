package register_client

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"slices"
)

func NewFleetRequest(
	redirectLocators []string,
	scopes []string,
) *Request {
	if len(scopes) == 0 {
		scopes = slices.Clone(constant.FleetScopes)
	}

	return NewRequest(
		redirectLocators,
		[]string{constant.GrantAuthorizationCode, constant.GrantRefreshToken},
		[]string{constant.ResponseCode},
		scopes,
		constant.AuthMethodClientSecretPost,
	)
}
