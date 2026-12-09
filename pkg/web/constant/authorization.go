package constant

import "time"

const (
	ProtectedResource = "/.well-known/oauth-protected-resource"
	ProtectedMethods  = "GET, OPTIONS"

	CallbackPortEnvironment = "CALLBACK_PORT"

	AuthorizationIssuerEnvironment           = "AUTHORIZATION_ISSUER"
	AuthorizationClientIdentifierEnvironment = "AUTHORIZATION_CLIENT_IDENTIFIER"
	AuthorizationClientSecretEnvironment     = "AUTHORIZATION_CLIENT_SECRET"
	AuthorizationEncryptionSecretEnvironment = "AUTHORIZATION_ENCRYPTION_SECRET"
	AuthorizationScopeEnvironment            = "AUTHORIZATION_SCOPE"
	CredentialMissingFormat                  = "%s not set, nor %s, %s and %s for gate\n"
	CredentialFixtureChildEnvironment        = "CREDENTIAL_FIXTURE_CHILD"

	SignInPath   = "/sign-in"
	CallbackPath = "/callback"
	SignOutPath  = "/sign-out"
	SignOutTitle = "Sign out"

	AuthorizationFlowCookie     = "authorization_flow"
	AuthorizationUserCookie     = "authorization_user"
	AuthorizationDefaultScope   = "openid profile email"
	AuthorizationSessionCeiling = 24 * time.Hour
	NonceParameter              = "nonce"
	ReturnParameter             = "return"
	TokenTypeHeader             = "typ"
	AccessTokenType             = "at+jwt"
	ClientIdentifierParameter   = "client_id"
	ClientIdentifierClaim       = "client_id"
	PostLogoutLocatorParameter  = "post_logout_redirect_uri"
	AudienceParameter           = "audience"

	ServiceTokenEnvironment = "SERVICE_TOKEN"
)

const (
	AuthorizationServer     = "authorization_servers"
	AuthorizationResource   = "resource"
	ResourceChallengeFormat = `Bearer resource_metadata="%s"`
)

const (
	ActorKindUser    = "user"
	ActorKindSession = "session"
	ActorKindService = "service"
	ActorKindNone    = "none"
)

const (
	KnownUserTable         = "known_users"
	KnownUserSubjectColumn = "subject"
	KnownUserNameColumn    = "name"
	KnownUserSeenColumn    = "seen_at"
)

const (
	TokenExchangeFailed     = "token exchange failed"
	ProviderDiscoveryFailed = "identity provider discovery failed"
	SignInRecordFailed      = "sign-in could not be recorded"
)
