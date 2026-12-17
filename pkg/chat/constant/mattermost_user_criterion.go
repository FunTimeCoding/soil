package constant

type MattermostUserCriterion int

const (
	MattermostUserCriterionUnset MattermostUserCriterion = iota
	MattermostUserIdentifierCriterion
	MattermostUserNameCriterion
)
