package constant

type JiraFieldCriterion int

const (
	JiraFieldCriterionUnset JiraFieldCriterion = iota
	JiraFieldIdentifierCriterion
	JiraFieldNameCriterion
)
