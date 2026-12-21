package constant

import (
	"regexp"
	"time"
)

const (
	TenantEnvironment = "AZURE_TENANT_IDENTIFIER"
	ClientEnvironment = "AZURE_CLIENT_IDENTIFIER"
	GraphHost         = "graph.microsoft.com"
	LoginHost         = "login.microsoftonline.com"
	KeychainService   = "gographd"
)

const (
	DeviceCodePath = "/%s/oauth2/v2.0/devicecode"
	TokenPath      = "/%s/oauth2/v2.0/token"
	AuthorizePath  = "/%s/oauth2/v2.0/authorize"
	LogoutPath     = "/%s/oauth2/v2.0/logout"
	KeysPath       = "/%s/discovery/v2.0/keys"
	IssuerPath     = "/%s/v2.0"
	DiscoveryPath  = "/%s/v2.0/.well-known/openid-configuration"
	UserLocator    = "https://graph.microsoft.com/oidc/userinfo"
)

const (
	CodeLifetime            = 10 * time.Minute
	TokenLifetime           = time.Hour
	TokenVersion            = "2.0"
	UnknownGrantCode        = 70000
	ExpiredGrantCode        = 70008
	RedeemedGrantCode       = 54005
	VerifierMismatchCode    = 501481
	UnknownApplicationCode  = 700016
	RedirectMismatchCode    = 50011
	InvalidClientSecretCode = 7000215
)

const (
	FixtureTenant            = "7f5c2a5e-0a1b-4c3d-8e9f-a0b1c2d3e4f5"
	FixtureObject            = "3d1e9b7a-5c2f-4e8d-9a6b-1f0c7e2d4a58"
	FixtureName              = "Alfa Bravo"
	FixturePreferredUsername = "alfa.bravo@example.org"
	FixtureVerifier          = "verifier-alfa-at-least-forty-three-characters-long"
)

const (
	ProfilePath  = "/v1.0/me"
	SelectFilter = "$select"
	TopFilter    = "$top"
	OrderFilter  = "$orderby"
	ExpandFilter = "$expand"
	MatchFilter  = "$filter"
	PageMaximum  = 50
)

const (
	ExpiredGrant          = "invalid_grant"
	InteractionRequired   = "interaction_required"
	InvalidClient         = "invalid_client"
	UnauthorizedClient    = "unauthorized_client"
	AccessDenied          = "access_denied"
	ExpiredDeviceCode     = "expired_token"
	DeclinedAuthorization = "authorization_declined"
)

const (
	AuthenticationMissing    = "graph authentication required: run gograph login"
	AuthenticationExpired    = "graph authentication expired: run gograph login"
	RegistrationRefused      = "graph app registration refused the authentication"
	AuthenticationUnfinished = "graph authentication not finished"
)

var DirectoryCode = regexp.MustCompile(`AADSTS[0-9]+`)
var Scopes = []string{
	"User.Read",
	"offline_access",
	"Team.ReadBasic.All",
	"Channel.ReadBasic.All",
	"Chat.Read",
	"ChannelMessage.Read.All",
	"ChatMessage.Send",
	"Chat.Create",
	"User.ReadBasic.All",
	"ChannelMessage.Send",
	"ChannelMember.Read.All",
}

const TeamsMessageKind = "message"
