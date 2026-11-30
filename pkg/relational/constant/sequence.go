package constant

const (
	SequenceHeld   = "SELECT count(*) FROM pg_sequences WHERE schemaname = current_schema() AND sequencename = ?"
	RenameSequence = "ALTER SEQUENCE ? RENAME TO ?"

	FixtureOldSequence = "notes_identifier_seq"
	FixtureNewSequence = "entries_identifier_seq"
)
