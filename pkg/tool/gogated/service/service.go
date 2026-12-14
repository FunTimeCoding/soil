package service

import (
	"authelia.com/provider/oauth2"
	"crypto/rsa"
	"github.com/funtimecoding/soil/pkg/directory/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store"
	"github.com/go-webauthn/webauthn/webauthn"
	"time"
)

type Service struct {
	store          *store.Store
	provider       oauth2.Provider
	webAuthn       *webauthn.WebAuthn
	signingKey     *rsa.PrivateKey
	keyIdentifier  string
	issuer         string
	superUserMail  string
	directory      face.DirectoryClient
	directoryGuard *peer.Guard
	clock          func() time.Time
}
