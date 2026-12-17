package constant

type UserCriterion int

const (
	UserCriterionUnset UserCriterion = iota
	UserIdentifierCriterion
	UserMailCriterion
	UserDirectoryCriterion
)
