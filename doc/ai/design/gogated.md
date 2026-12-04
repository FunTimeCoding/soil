# gogated

`pkg/tool/gogated` is soil's own OAuth 2.0 and OpenID Connect authorization
server, built on `github.com/ory/fosite`. It signs people in from local
accounts and an optional LDAP directory, and issues codes, access, refresh and
ID tokens to the daemons that sign on through soil's client
(`doc/ai/design/sign-on.md`). It has no upstream provider: it is the provider.

## Layout

| Package | Does |
|---|---|
| `pkg/tool/gogated/server` | the protocol routes: discovery, keys, authorize, token, register, logout |
| `pkg/tool/gogated/web` | the administrator's pages: clients and sessions |
| `pkg/tool/gogated/model_context` | MCP tools for clients |
| `pkg/tool/gogated/service` | fosite provider, sign-in, directory checks, refresh checks, cleaning |
| `pkg/tool/gogated/store` | fosite's storage and gogated's own tables, relational (postgres or sqlite) |
| `pkg/tool/gogated/types/token_session` | the session stored with every token |
| `pkg/tool/gogated/migrate` | schema and the client scope backfill |

## Protocol

| Route | What |
|---|---|
| `/.well-known/openid-configuration`, `/.well-known/oauth-authorization-server` | discovery: endpoints at the issuer's root, scopes `openid`, `offline_access`, `profile`, `email`, the claims it gives, code flow, S256 |
| `route:/jwks` | the RSA signing key (2048 bits, made once and stored) |
| `route:/authorize` | GET: a living sign-in session skips the form (unless `prompt=login` or an exceeded `max_age`), else the login form; POST: the form's credentials |
| `route:/token` | code and refresh grants; client secret in the body, in basic auth, or none for public clients |
| `route:/register` | RFC 7591 dynamic registration, protocol defaults (scope `openid`) |
| `route:/logout` | GET asks, POST signs out of every service: the sign-in session and its refresh tokens |

PKCE is enforced. Access tokens are opaque HMAC tokens of an hour, ID tokens
RS256 of an hour, codes live ten minutes.

## Sign-in

- **Sources.** A local account (mail and bcrypt password), or the directory
  when `LDAP_HOST` is set (`pkg/directory`). A directory sign-in binds as the
  user, requires membership of the group `LDAP_GROUP_FILTER` names, and
  mirrors the entry (account, mail, name) into the user table, refreshed on
  each sign-in; a directory mail that a local account already holds is a
  conflict. The directory sits behind a peer guard: while it is away the form
  says so and local accounts still sign in.
- **Sessions.** A login session (five minutes) carries one authorize request
  through the form. A sign-in session (cookie `gogated_session`) lasts until
  seven days idle or thirty days after sign-in; a worker cleans expired ones
  every minute.
- **Single sign-on** reuses a sign-in session after checking the user again:
  the row exists and the directory still allows it (`Service.AllowedUser`).
- **The administrator** is the account whose mail equals
  `GATE_SUPER_USER_MAIL`, seeded with `GATE_SUPER_USER_PASSWORD` into an empty
  user table. gogated signs its administrator in to its own pages through
  soil's client against itself, with the seeded admin client.

## Tokens

- **ID token.** `sub` is the user's identifier, the same for every client
  (subject type public). For the granted scopes the user row adds standard
  claims (`user.User.IdentityClaims`): for `profile`, `name` (name, else
  account, else mail) and `preferred_username` (account, else mail); for
  `email`, `email` and `email_verified`, true for a directory user, whose mail
  the organisation keeps, false for a local account. The claims ride fosite's
  extra claims, stored with the session.
- **Token session.** Every token is stored with gogated's session type
  (`token_session.Session`), which adds the sign-in session that issued it.
  The link stays on the server, never in a token; refresh tokens also carry it
  in their `authentication_session` column.
- **Refresh.** Rotation on every use; a replayed, already rotated token
  revokes its whole family. Before fosite answers a refresh,
  `Service.CheckRefresh` checks the user as single sign-on does and the
  sign-in time (`auth_time`, kept through every rotation) against the thirty
  days of a sign-in session, on the service's clock (`option.Clock`). A
  refused refresh revokes the family and answers `invalid_grant`; a directory
  that cannot be reached answers `temporarily_unavailable` and keeps the
  token. A refresh returns no new ID token: the standard leaves it optional
  and no client here needs one.
- **Revocation.** Signing out, or deleting a sign-in session, revokes that
  session's refresh tokens; revoking the other sessions revokes every refresh
  token but the current session's. Tokens issued before the link existed are
  reached only by the user check and the thirty days.

## Clients

A client row holds its redirect locators, grants, response types, scopes and
how it authenticates. Fleet clients - from the administrator's pages and the
`create_client` MCP tool - get code and refresh grants, `client_secret_post`
and the scopes `openid offline profile email`; the seeded admin client the
same. A client may only ask for the scopes it allows, so the migration adds
`profile` and `email` to every client that allows `openid`, on every start
and before seeding. Secrets are bcrypt hashes, shown once.

## Administration

| Surface | What |
|---|---|
| Pages | clients (list, create, detail, delete), sessions (list, delete one, revoke all others) |
| MCP | `list_client`, `create_client`, `update_client`, `delete_client` |

The pages are `Session` routes behind gogated's own check: signed in, and the
administrator.

## Configuration

| Environment | Meaning |
|---|---|
| `GATE_ISSUER` | the issuer, exactly the address gogated is reached at |
| `GATE_SECRET` | fosite's global secret, and the admin client's cookie key |
| `GATE_SUPER_USER_MAIL`, `GATE_SUPER_USER_PASSWORD` | the administrator |
| `GATE_ADMIN_CLIENT_IDENTIFIER`, `GATE_ADMIN_CLIENT_SECRET` | the admin client gogated seeds and signs in with |
| `LDAP_*` | the directory, from `pkg/directory`; unset means local accounts only |

The database comes from the usual flags (`--postgres`, `--lite`).

## Testing

- `pkg/tool/gogated/unit/base` serves gogated in process at its own address:
  it claims its port first and sets the issuer to it, since a relying party
  checks that discovery and the ID token name the address it asked.
- `pkg/tool/gogated/unit/flow_tester` walks the protocol by hand (authorize,
  login, code, refresh, discovery, registration, logout) and signs in through
  soil's client: a relying party (`pkg/web/authorization/relying_server`)
  registered as a fleet client, and gogated's own administrator sign-in.
- The directory is the mock client (`pkg/directory/mock_client`), with
  membership and outages set per test; a test clock (`base.WithClock`) moves
  time for the refresh checks.
