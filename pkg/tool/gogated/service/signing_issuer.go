package service

import (
	"authelia.com/provider/jose"
	"authelia.com/provider/oauth2/token/jwt"
	"crypto/rsa"
	"github.com/funtimecoding/soil/pkg/errors"
)

func signingIssuer(
	signingKey *rsa.PrivateKey,
	keyIdentifier string,
) *jwt.DefaultIssuer {
	result, e := jwt.NewDefaultIssuer(
		jose.JSONWebKey{
			Key:       signingKey,
			KeyID:     keyIdentifier,
			Algorithm: string(jose.RS256),
			Use:       jwt.JSONWebTokenUseSignature,
		},
	)
	errors.PanicOnError(e)

	return result
}
