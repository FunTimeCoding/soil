package constant

type EntryCriterion int

const (
	EntryCriterionUnset EntryCriterion = iota
	EntryIdentifierCriterion
	EntryTitleCriterion
)
