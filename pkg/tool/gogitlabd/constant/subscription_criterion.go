package constant

type SubscriptionCriterion int

const (
	SubscriptionCriterionUnset SubscriptionCriterion = iota
	SubscriptionCallsignCriterion
	SubscriptionRequestCriterion
)
