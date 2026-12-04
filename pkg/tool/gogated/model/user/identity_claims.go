package user

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"slices"
)

func (u *User) IdentityClaims(granted []string) map[string]any {
	result := map[string]any{}

	if slices.Contains(granted, constant.ScopeProfile) {
		result["name"] = firstFilled(u.Name, u.Account, u.Mail)
		result[constant.ClaimPreferredUsername] = firstFilled(u.Account, u.Mail)
	}

	if slices.Contains(granted, constant.ScopeEmail) && u.Mail != "" {
		result[constant.ClaimEmail] = u.Mail
		result[constant.ClaimEmailVerified] = u.Source == constant.SourceDirectory
	}

	return result
}
