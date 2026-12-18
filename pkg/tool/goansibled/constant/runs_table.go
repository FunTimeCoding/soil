package constant

const (
	RunsTable  = "playbook_runs"
	PauseTable = "playbook_pause"
	EventTable = "playbook_run_events"
	TaskTable  = "playbook_task_results"

	RunIdentifierEquals   = "run_identifier = ?"
	RunIdentifierExcluded = "run_identifier NOT IN (?)"
	SequenceColumn        = "sequence"
	IdentifierColumn      = "id"
)
