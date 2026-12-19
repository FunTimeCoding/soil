package constant

type InputKind string

const (
	InputKindChoice     InputKind = "choice"
	InputKindOther      InputKind = "other"
	InputKindConstraint InputKind = "constraint"
)
