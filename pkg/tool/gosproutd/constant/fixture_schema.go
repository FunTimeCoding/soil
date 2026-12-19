package constant

const (
	FixtureOldSeedRow = `INSERT INTO seed (name, path, content_hash, content, position, created_at, updated_at, modified_at)
VALUES ('alfa', 'alfa.md', 'bravo', 'charlie', 1, '2026-01-02 03:04:05', '2026-01-03 03:04:05', '2026-01-04 03:04:05')`
	FixtureOldDecisionRow = `INSERT INTO decision (session, question, default_action, state, bumped, answer, answer_kind, answer_channel, created_at, updated_at, answered_at, seen_at, pulsed_at)
VALUES ('delta', 'echo', 'foxtrot', 'answered', 0, 'golf', 'choice', 'queue', '2026-01-02 03:04:05', '2026-01-03 03:04:05', '2026-01-05 03:04:05', '2026-01-06 03:04:05', '2026-01-07 03:04:05')`
)
