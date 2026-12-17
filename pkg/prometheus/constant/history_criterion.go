package constant

type HistoryCriterion int

const (
	HistoryCriterionUnset HistoryCriterion = iota
	HistoryNameCriterion
	HistoryIdentifiersCriterion
	HistoryWindowCriterion
)
