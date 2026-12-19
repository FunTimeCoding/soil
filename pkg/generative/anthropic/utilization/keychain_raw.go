package utilization

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system/keychain"
)

func keychainRaw(x context.Context) string {
	return keychain.Password(x, constant.AnthropicCredentialService)
}
