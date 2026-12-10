package daemon

import (
	"context"
	"crypto/rand"
	"fmt"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func installCredential(
	x context.Context,
	c face.LadybirdClient,
) string {
	secret := rand.Text()[:constant.CredentialSecret]
	errors.PanicOnError(
		c.AddPreloadScript(
			x,
			fmt.Sprintf(
				constant.CredentialScript,
				notation.Encode(secret, false),
			),
			constant.CredentialChannel,
		),
	)
	errors.PanicOnError(c.Subscribe(x, browserConstant.LadybirdMessageEvent))

	return secret
}
