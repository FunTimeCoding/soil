package constant

type GroupCriterion int

const (
	GroupCriterionUnset GroupCriterion = iota
	GroupPathCriterion
	GroupNameCriterion
)
