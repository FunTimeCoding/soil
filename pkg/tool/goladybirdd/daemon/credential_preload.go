package daemon

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/request"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func credentialPreload(secret string) *request.Preload {
	return request.NewPreload(
		fmt.Sprintf(constant.CredentialScript, notation.Encode(secret, false)),
		constant.CredentialChannel,
	)
}
