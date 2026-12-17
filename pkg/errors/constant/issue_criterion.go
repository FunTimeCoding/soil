package constant

type IssueCriterion int

const (
	IssueCriterionUnset IssueCriterion = iota
	IssueIdentifierCriterion
	IssueShortCriterion
)
