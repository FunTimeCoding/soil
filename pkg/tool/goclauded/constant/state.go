package constant

type State string

const (
	StateOpen       State = "open"
	StateDecided    State = "decided"
	StateDeclined   State = "declined"
	StateIrrelevant State = "irrelevant"
	StatePostponed  State = "postponed"
)
