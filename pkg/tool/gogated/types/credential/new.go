package credential

import "github.com/funtimecoding/soil/pkg/tool/gogated/constant"

func New(
	identifier string,
	secret string,
) *Credential {
	result := &Credential{Identifier: identifier, Secret: secret}

	if secret != "" {
		result.Notice = constant.SecretNotice
	}

	return result
}
