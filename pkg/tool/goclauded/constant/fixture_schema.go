package constant

const (
	FixtureOldSessionRow = `INSERT INTO session (identifier, started_at, last_active_at, last_prompt_at, closed_at)
VALUES ('alfa', '2026-01-02 03:04:05+00:00', '2026-01-03 03:04:05+00:00', '2026-01-04 03:04:05+00:00', '2026-01-05 03:04:05+00:00')`
	FixtureOldCompletionRow = `INSERT INTO completion (session_identifier, name, created_at, completed_at)
VALUES ('alfa', 'bravo', '2026-01-06 03:04:05+00:00', '2026-01-07 03:04:05+00:00')`
)
