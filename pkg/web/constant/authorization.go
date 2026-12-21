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
	CredentialMissingFormat                  = "%s not set, nor %s, %s and %s for gate, nor a login: run gogate login\n"
	CredentialFixtureChildEnvironment        = "CREDENTIAL_FIXTURE_CHILD"
	LoginClient                              = "gogate"
	LoginTimeout                             = 5 * time.Minute
	AuthenticationRefusedFormat              = "gate refused the authentication: %s"
	AuthenticationStateMismatch              = "the authentication came back for another request"
	AuthenticationNoIdentity                 = "gate answered without naming the authenticated user"
	AuthenticatedPage                        = "Authenticated. You can close this tab."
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
	AuthenticationMissingFormat              = "not authenticated at %s: run gogate login"
	AuthenticationEndedFormat                = "the authentication at %s has ended: run gogate login"
	TokenRefusedFormat                       = "the token endpoint refused: %s"
	InvalidGrant                             = "invalid_grant"

	CallbackPath = "/callback"
	LogoutTitle  = "Log out"

	AuthorizationFlowCookie     = "authorization_flow"
	AuthorizationUserCookie     = "authorization_user"
	AuthorizationDefaultScope   = "openid profile email"
	AuthorizationSessionCeiling = 24 * time.Hour
	NonceParameter              = "nonce"
	MaximumAgeParameter         = "max_age"
	FreshAuthenticationSkew     = time.Minute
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
	TokenExchangeFailed          = "token exchange failed"
	ProviderDiscoveryFailed      = "identity provider discovery failed"
	AuthenticationRecordFailed   = "authentication could not be recorded"
	AuthenticationNotRecent      = "the provider did not confirm a recent authentication"
	RecentAuthenticationRequired = "this needs a recent authentication: reload the page to log in again"
)
