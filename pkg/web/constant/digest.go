package constant

const (
	DigestUser        = "username"
	DigestRealm       = "realm"
	DigestNonce       = "nonce"
	DigestOpaque      = "opaque"
	DigestLocation    = "uri"
	DigestCount       = "nc"
	DigestClientNonce = "cnonce"
	DigestResponse    = "response"
)

const (
	DigestAuthorizationFormat = `Digest username="%s", realm="%s", nonce="%s", uri="%s", qop=%s, nc=%s, cnonce="%s", response="%s", algorithm=%s`
	DigestChallengeFormat     = `Digest realm="%s", nonce="%s", opaque="%s", qop="auth", algorithm=MD5`
	DigestOpaqueFormat        = `%s, opaque="%s"`
	DigestCountFormat         = "%08x"
	DigestClientNonceLength   = 8
	DigestProtection          = "auth"
	DigestAlgorithm           = "MD5"
)

const (
	DigestFixtureRealm       = "alfa@example.org"
	DigestFixtureOpaque      = "5ccc069c403ebaf9f0171e9517f40e41"
	DigestFixtureFirstNonce  = "dcd98b7102dd2f0e8b11d0f600bfb0c093"
	DigestFixtureSecondNonce = "e4b1c0a2f39d8e7c6b5a49382716f0ed12"
	DigestFixtureAnswer      = "answered"
)
