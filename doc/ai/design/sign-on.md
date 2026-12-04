# Sign-on

`pkg/web/authorization/client` signs people in to a daemon's web pages through
OpenID Connect: authorization code with PKCE, a confidential client, the ID
token verified with `github.com/coreos/go-oidc/v3`. It is a plain standards
client: the same code signs in against soil's own authorization server
(gogated, `doc/ai/design/gogated.md`) and against an external provider such as
Microsoft Entra, and a daemon picks the provider by configuration alone. Nothing
in the client names a provider.

## Where it sits

| Part | Package | Does |
|---|---|---|
| Client | `pkg/web/authorization/client` | sign-in, callback, sign-out, the session check |
| Signed-in user | `pkg/web/authorization/signed_user` | who signed in: `sub`, name, preferred username, mail, expiry |
| Guard | `pkg/web/guard` | `Session` routes run the client's check; `guard.User(r)`, `guard.Subject(r)` |
| Option | `pkg/web/option` | `option.Web.Authorization` builds the client; the guard mounts it |

With `Authorization` set, `o.Web.Guard` mounts the client: `route:/sign-in`,
`route:/callback` and `route:/sign-out` open, the client's `Require` as the
guard's session check, and the client's hook setter behind `g.SignedIn`. A
`Session` route also answers to the service token; such a request carries no
user (`service-tool/web.md`, Routes and guarding).

## Flow

| Step | Route | What happens |
|---|---|---|
| Sign-in | `route:/sign-in` | Discover the provider (`issuer/.well-known/openid-configuration`, once, retried after a failure). Seal verifier, state, nonce, the return path and the callback into the `authorization_flow` cookie. Redirect to the discovered authorize endpoint with `response_type=code`, the scope, state, nonce and the S256 challenge |
| Provider | provider's | The provider signs the person in its own way and redirects to the callback with code and state |
| Callback | `route:/callback` | Open the flow cookie, compare state, exchange the code at the discovered token endpoint, verify the ID token (issuer, audience, signature, expiry), compare the nonce, build the user, call the hook, set the `authorization_user` cookie, clear the flow cookie, redirect to the return path |
| Session check | every `Session` route | Read the user cookie; no user or an expired one redirects to `route:/sign-in` with the page asked for as `return` |
| Sign-out | `route:/sign-out` | Clear the user cookie, redirect to the provider's end-session endpoint from discovery, or to `/` |

- Endpoints come from discovery, never from the issuer's shape: Entra's issuer
  ends in `/v2.0` while its endpoints sit under `/oauth2/v2.0/`.
- The nonce is the client's to compare; go-oidc's verifier does not.
- The return path is kept only when it is local: one leading `/`, not `//`
  and not `/\`; anything else becomes `/`, so sign-in is no open redirect.
- A failed discovery or code exchange answers 502 with the provider's reason
  (its `error_description`), reported when reportable.

## Cookies

| Cookie | Holds | Lifetime |
|---|---|---|
| `authorization_flow` | verifier, state, nonce, return path, callback | the sign-in round trip |
| `authorization_user` | the signed-in user, sealed | the user's expiry |

Both are AES-GCM sealed with a key derived from
`AUTHORIZATION_ENCRYPTION_SECRET`, `HttpOnly`, `SameSite=Lax`, and `Secure`
when the callback locator is https, so a plain-http localhost callback works.
The expiry is the ID token's own, capped at 24 hours, and is checked on
every read, not only by the browser. There is no server-side session store.

## Who signed in

The callback builds a `signed_user.User` from the verified ID token: `sub`,
and `name`, `preferred_username` and `email` when the provider sends them.
`sub` is the user's identifier within the provider; a provider may give each
client a different one (Entra does), so a daemon keys its rows on `sub` and
compares it only within itself.

- The sign-in hook hands the user to the daemon before any session exists. A
  daemon registers it in its `Mount` with `g.SignedIn(hook)`, beside the
  session routes, so the daemon and its tests wire it through the same code;
  a guard without sign-on refuses it, as it refuses a session route. A daemon
  that shows who acted keeps the last-known name per `sub` there and resolves
  names from it locally, never by asking the provider at render time and
  never from a copy in each row.
- A hook that fails refuses the sign-in: no cookie, a 500 saying the sign-in
  could not be recorded, the error reported. So a `sub` in a daemon's rows
  always has a name on hand.
- A `Session` handler reads `guard.User(r)`; `guard.Subject(r)` stays the
  `sub`.

## What it leaves to the provider

- Who may sign in. Entra's enterprise application restricts it by user
  assignment; gogated by its sources and directory group. The client has no
  role check.
- How often a person types a password: the provider's own session and
  policy. When the user cookie expires, sign-in is one redirect that the
  provider answers without asking while its session lasts.
- Refresh tokens: the client asks for none. A refresh token serves a client
  acting for a user who is away; a sign-in needs none, and keeping one per
  user would make every daemon a holder of long-lived secrets.

## Configuration

`client.NewEnvironment()` reads:

| Environment | Meaning |
|---|---|
| `AUTHORIZATION_ISSUER` | the provider's issuer, exactly as its discovery names it |
| `AUTHORIZATION_CLIENT_IDENTIFIER`, `AUTHORIZATION_CLIENT_SECRET` | the daemon's registration at the provider |
| `AUTHORIZATION_ENCRYPTION_SECRET` | the cookie key |
| `AUTHORIZATION_SCOPE` | optional; `openid profile email` by default |
| `PUBLIC_LOCATOR` | the daemon's public address; the callback is its `route:/callback` |

A provider must allow the scopes the client asks for: gogated refuses a scope
outside a client's allow-list with `invalid_scope`, so gogated is deployed
before or with the daemons whose client asks for more.

## Testing

Every change is tested through both kinds of provider:

| Provider | Stand-in | Where |
|---|---|---|
| gogated | the real one, in process, served at its own address | `pkg/tool/gogated/unit/flow_tester` |
| Entra | `pkg/microsoft/identity_server`, built from Microsoft's documentation | `pkg/web/unit/sign_on_tester` |

- `pkg/web/authorization/relying_server` is the relying party both use: the
  client mounted with one session page on its own claimed port, the
  registration handed in by the caller, a hook that records each signed-in
  user and can be told to fail.
- The Entra fake serves a single tenant's v2.0 layout (issuer
  `/<tenant>/v2.0`, authorize, token and logout under `/<tenant>/oauth2/v2.0/`,
  keys at `/<tenant>/discovery/v2.0/keys`), leaves
  `code_challenge_methods_supported` out of discovery as some of Entra's own
  clusters do, checks the client secret, the redirect locator, the PKCE
  verifier and the code's age, and answers in Entra's error shape. Its RS256
  ID token carries a `sub` that differs per client, `oid` and `tid`, the
  nonce, `name` and `preferred_username` for `profile`, and `email` only for
  a user who has one. The error numbers for a bad verifier (501481), an
  expired code (70008) and a reused code (54005) follow Microsoft's error
  catalogue by name; a sign-in against a real registration confirms them.
  Options leave the nonce out, refuse discovery and shorten the code's life.
- `pkg/web/authorization/authorization_tester` builds a client against an
  Entra fake started per test, registered with the callback it is given; the
  test battery's `WithSignOn()` (`testing/served.md`) uses it with the
  battery's own callback. `SignedTarget` sends a request as a signed-in test
  user without a sign-in; `SignIn` signs in for real through the fake, so the
  daemon's hook runs.
