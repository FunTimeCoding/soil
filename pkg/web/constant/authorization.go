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
	AuthorizationTrustFileEnvironment        = "AUTHORIZATION_TRUST_FILE"
	CredentialMissingFormat                  = "%s not set, nor %s, %s and %s for gate, nor a sign-in: run gogate login\n"
	CredentialFixtureChildEnvironment        = "CREDENTIAL_FIXTURE_CHILD"
	SignInClient                             = "gogate"
	SignInTimeout                            = 5 * time.Minute
	SignInRefusedFormat                      = "gate refused the sign-in: %s"
	SignInStateMismatch                      = "the sign-in came back for another request"
	SignInNoIdentity                         = "gate answered without naming the signed-in user"
	SignedInPage                             = "Signed in. You can close this tab."
	IdentityTokenField                       = "id_token"
	NameClaim                                = "name"
	AuthenticationTimeClaim                  = "auth_time"
	RefreshGrant                             = "refresh_token"
	GrantTypeParameter                       = "grant_type"
	TokenRefreshMargin                       = time.Minute
	TokenCacheMode                           = 0o600
	TokenCacheDirectoryMode                  = 0o700
	TokenCacheSuffix                         = ".json"
	TokenLockName                            = "lock"
	SignInMissingFormat                      = "not signed in at %s: run gogate login"
	SignInEndedFormat                        = "the sign-in at %s has ended: run gogate login"
	TokenRefusedFormat                       = "the token endpoint refused: %s"
	InvalidGrant                             = "invalid_grant"

	SignInPath   = "/sign-in"
	CallbackPath = "/callback"
	SignOutPath  = "/sign-out"
	SignOutTitle = "Sign out"

	AuthorizationFlowCookie     = "authorization_flow"
	AuthorizationUserCookie     = "authorization_user"
	AuthorizationDefaultScope   = "openid profile email"
	AuthorizationSessionCeiling = 24 * time.Hour
	NonceParameter              = "nonce"
	MaximumAgeParameter         = "max_age"
	FreshSignInSkew             = time.Minute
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
	ClaudeSessionHeader      = "X-Claude-Session"
	ClaudeSessionEnvironment = "GOCLAUDE_NAME"
)

const (
	KnownUserTable           = "known_users"
	KnownUserSubjectColumn   = "subject"
	KnownUserNameColumn      = "name"
	KnownUserLastVisitColumn = "last_visit_time"

	OldKnownUserLastVisitColumn = "seen_at"
)

const (
	FixtureFreshPath   = "/fresh"
	FixtureFreshWithin = 5 * time.Minute
)

const (
	TokenExchangeFailed     = "token exchange failed"
	ProviderDiscoveryFailed = "identity provider discovery failed"
	SignInRecordFailed      = "sign-in could not be recorded"
	SignInNotRecent         = "the provider did not confirm a recent sign-in"
	RecentSignInRequired    = "this needs a recent sign-in: reload the page to sign in again"
)
