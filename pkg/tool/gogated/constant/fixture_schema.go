package constant

const (
	FixtureOldAuthenticationSessionRow = `INSERT INTO authentication_session (identifier, user_identifier, authenticated_at, last_used_at, created_at)
VALUES ('alfa', 'bravo', '2026-01-02 03:04:05+00:00', '2026-01-03 03:04:05+00:00', '2026-01-04 03:04:05+00:00')`
	FixtureOldUsedNonceRow = `INSERT INTO used_nonce (client_identifier, value, expires_at)
VALUES ('charlie', 'delta', '2026-01-05 03:04:05+00:00')`
)
