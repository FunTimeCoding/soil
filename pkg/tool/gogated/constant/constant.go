package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"time"
)

var Identity = identity.New(
	"gogated",
	"OAuth 2.0 / OIDC authorization server",
	"gogated",
)

const (
	SecretEnvironment                = "GATE_SECRET"
	SuperUserMailEnvironment         = "GATE_SUPER_USER_MAIL"
	SuperUserPasswordEnvironment     = "GATE_SUPER_USER_PASSWORD"
	IssuerEnvironment                = "GATE_ISSUER"
	AdminClientIdentifierEnvironment = "GATE_ADMIN_CLIENT_IDENTIFIER"
	AdminClientSecretEnvironment     = "GATE_ADMIN_CLIENT_SECRET"

	CookieName               = "gogated_login"
	AuthenticationCookieName = "gogated_session"

	MailField         = "mail"
	PasswordField     = "password"
	PasswordInputType = "password"

	ClientKind   = "client"
	SecretNotice = "the secret is shown only once - save it now"

	ListClient   = "list_client"
	CreateClient = "create_client"
	UpdateClient = "update_client"
	DeleteClient = "delete_client"

	SourceField     = "source"
	SourceLocal     = "local"
	SourceDirectory = "directory"

	LocalLabel               = "Local account"
	DirectoryLabel           = "Directory"
	MailLabel                = "Mail"
	AccountLabel             = "Mail or account"
	LocalRejectedMessage     = "No local account with those credentials"
	DirectoryRejectedMessage = "The directory rejected those credentials"
	DirectoryAwayMessage     = "The directory can't be reached right now. Try again shortly, or sign in with a local account."

	LoginSessionTimeToLive     = 5 * time.Minute
	CleanInterval              = time.Minute
	DirectoryPeer              = "directory"
	RedirectOrAudienceRequired = "a client needs a redirect locator or a daemon to call"
	AudienceRequired           = "a machine token names the daemon it opens in audience"
	AudienceNotListed          = "the client does not list %s in its audiences"
	NameRequired               = "a client calling daemons needs its daemon's name"
	ClientTaken                = "client %s already exists"
	CleanFailed                = "clean deferred: %v"

	AuthenticationIdleTimeToLive     = 7 * 24 * time.Hour
	AuthenticationAbsoluteTimeToLive = 30 * 24 * time.Hour

	ClientsTitle             = "Clients"
	ClientsPath              = "/"
	CreateTitle              = "Create Client"
	CreatePath               = "/clients/create"
	SessionsTitle            = "Sessions"
	SessionsPath             = "/sessions"
	SessionsRevokeOthersPath = "/sessions/revoke-others"
	LogoutPath               = "/logout"
	SignOutTitle             = "Sign out"
	WarningClass             = "warning"
	ClientsPrefix            = "/clients/"
	DeleteSuffix             = "/delete"
	IdentifierParameter      = "identifier"
	PublicParameter          = "public"
	StateParameter           = "state"
	IdentifierPattern        = "{identifier}"
	DaemonField              = "daemon"
	LocatorsField            = "redirect_locators"
	AudiencesField           = "audiences"
	ScopesField              = "scopes"

	GrantAuthorizationCode      = "authorization_code"
	GrantRefreshToken           = "refresh_token"
	GrantClientCredentials      = "client_credentials"
	ResponseCode                = "code"
	PromptParameter             = "prompt"
	PromptLogin                 = "login"
	MaxAgeParameter             = "max_age"
	ScopeOpenIdentity           = "openid"
	ScopeOffline                = "offline"
	ScopeOfflineAccess          = "offline_access"
	ScopeProfile                = "profile"
	ScopeEmail                  = "email"
	ClaimEmail                  = "email"
	ClaimEmailVerified          = "email_verified"
	ClaimPreferredUsername      = "preferred_username"
	ClaimSubject                = "sub"
	AuthMethodClientSecretPost  = "client_secret_post"
	AuthMethodClientSecretBasic = "client_secret_basic"
	AuthMethodNone              = "none"
	AlgorithmRS256              = "RS256"
	KeyTypeRSA                  = "RSA"
	KeyUseSigning               = "sig"
	SubjectTypePublic           = "public"
	ChallengeMethodS256         = "S256"
)

const InlineStyle = `
.warning { color: var(--pico-del-color); font-weight: bold; }
.facts code { word-break: break-all; }
fieldset[role="group"] > button { white-space: nowrap; }
`

const (
	FixtureSecret      = "test-secret-at-least-32-bytes!xy"
	FixtureMail        = "admin@test.internal"
	FixturePassword    = "password"
	FixtureAdminClient = "gogated-admin"
	FixtureAdminSecret = "admin-secret"
)

const (
	PasskeyDisplayName  = "gate"
	PasskeyHandleLength = 64
	PasskeyHandleKind   = "passkey_handle"
	UserKind            = "user"
	LoginSessionGone    = "the sign-in expired - start again from the service"

	PasskeyBeginPath       = "/authorize/passkey/begin"
	PasskeyFinishPath      = "/authorize/passkey/finish"
	PasskeyCredentialField = "credential"
	PasskeyRejectedMessage = "That passkey was not accepted"

	PasskeyFormIdentifier    = "passkey"
	PasskeyButtonIdentifier  = "passkey-button"
	PasskeyFailureIdentifier = "passkey-failure"
	MediationParameter       = "mediation"
	PasskeyAutocomplete      = "username webauthn"
	PasskeyButtonLabel       = "Sign in with a passkey"

	PasskeyKind                       = "passkey"
	PasskeysTitle                     = "Passkeys"
	PasskeysPath                      = "/passkeys"
	PasskeysPrefix                    = "/passkeys/"
	PasskeyEnrolmentBeginPath         = "/passkeys/begin"
	PasskeyEnrolmentFinishPath        = "/passkeys/finish"
	RenameSuffix                      = "/rename"
	PasskeyNameField                  = "passkey_name"
	PasskeyDefaultName                = "Passkey"
	PasskeyEnrolmentCookie            = "gogated_enrolment"
	PasskeyEnrolmentTimeToLive        = 5 * time.Minute
	PasskeyFreshWithin                = 5 * time.Minute
	PasskeyEnrolmentGone              = "the enrolment expired - add the passkey again"
	PasskeyEnrolmentRejected          = "the authenticator's answer was not accepted"
	PasskeyEnrolmentFormIdentifier    = "passkey-enrol"
	PasskeyEnrolmentFailureIdentifier = "passkey-enrol-failure"
	PasskeyAddLabel                   = "Add passkey"
)
