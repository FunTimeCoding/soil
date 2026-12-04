package client

import (
	"crypto/aes"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"strings"
)

func New(
	issuer string,
	identifier string,
	secret string,
	signInPath string,
	callbackLocator string,
	encryptionKey []byte,
) *Client {
	block, e := aes.NewCipher(encryptionKey)
	errors.PanicOnError(e)
	seal, e := newSeal(block)
	errors.PanicOnError(e)
	p := stall_client.New().Build()
	secure := strings.HasPrefix(callbackLocator, constant.SecurePrefix)

	return &Client{
		issuer:          issuer,
		identifier:      identifier,
		secret:          secret,
		signInPath:      signInPath,
		callbackLocator: callbackLocator,
		scope:           constant.AuthorizationDefaultScope,
		secure:          secure,
		seal:            seal,
		requester:       newRequester(issuer).WithClient(p.Client()),
		pool:            p,
	}
}
