package constant

const (
	DecisionKind          = "decision"
	IdentifierColumn      = "identifier"
	PulseTimeColumn       = "pulse_time"
	StateColumn           = "state"
	DecisionSessionColumn = "session"
	MaximumTurnLength     = 300
	MaximumTurnCount      = 3

	SeedDirectoryEnvironment = "SEED_DIRECTORY"
)

const (
	PushDecision   = "push_decision"
	DecisionStatus = "decision_status"
	AddTurn        = "add_turn"
	ClearDecision  = "clear_decision"
	BumpDecision   = "bump_decision"

	PromptParameter        = "prompt"
	DefaultActionParameter = "default_action"
	OptionParameter        = "options"
	FrameParameter         = "frames"
	UnderstandingParameter = "understanding"
	HeardParameter         = "heard"

	PromptField    = "prompt"
	InputField     = "input"
	InputKindField = "input_kind"
)
