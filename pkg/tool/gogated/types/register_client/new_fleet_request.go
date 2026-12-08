package register_client

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"slices"
)

func NewFleetRequest(
	name string,
	redirectLocators []string,
	audiences []string,
	scopes []string,
) *Request {
	result := NewRequest(
		nil,
		nil,
		nil,
		nil,
		constant.AuthMethodClientSecretPost,
	)
	result.Name = name

	if len(redirectLocators) > 0 {
		if len(scopes) == 0 {
			scopes = slices.Clone(constant.FleetScopes)
		}

		result.RedirectLocators = redirectLocators
		result.GrantTypes = append(
			result.GrantTypes,
			constant.GrantAuthorizationCode,
			constant.GrantRefreshToken,
		)
		result.ResponseTypes = []string{constant.ResponseCode}
		result.Scopes = scopes
	}

	if len(audiences) > 0 {
		result.GrantTypes = append(
			result.GrantTypes,
			constant.GrantClientCredentials,
		)
		result.Audiences = audiences
	}

	return result
}
