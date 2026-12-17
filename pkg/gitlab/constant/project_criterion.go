package constant

type ProjectCriterion int

const (
	ProjectCriterionUnset ProjectCriterion = iota
	ProjectIdentifierCriterion
	ProjectPathCriterion
)
