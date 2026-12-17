package constant

type PrefixCriterion int

const (
	PrefixCriterionUnset PrefixCriterion = iota
	PrefixNetworkCriterion
	PrefixDescriptionCriterion
)
