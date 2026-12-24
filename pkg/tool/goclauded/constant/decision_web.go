package constant

const (
	DecisionSessionsTitle = "Decisions"
	DecisionCountersTitle = "Decision counters"

	DecisionSessionsPath = "/decisions"
	DecisionSessionPath  = "/decisions/session"
	DecisionPath         = "/decisions/decision"
	DecidePath           = "/decisions/decide"
	DismissPath          = "/decisions/dismiss"
	ReplyPath            = "/decisions/reply"
	DecisionCountersPath = "/decisions/counters"

	DecisionSessionsEvent = "decision_sessions"
	DecisionsEvent        = "decisions"
	DecisionCountersEvent = "decision_counters"

	SessionParameter    = "session"
	IdentifierParameter = "identifier"
	ContentParameter    = "content"
	OpenParameter       = "open"
	ValueParameter      = "value"
	StateParameter      = "state"
	KindParameter       = "kind"

	DecisionMarkPrefix = "decision-"
	CounterNoteClass   = "counter-note"

	StatusPart  = "status"
	ChoicePart  = "choices"
	DismissPart = "dismiss"
	ThreadPart  = "thread"
)
