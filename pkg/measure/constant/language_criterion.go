package constant

type LanguageCriterion int

const (
	LanguageCriterionUnset LanguageCriterion = iota
	LanguageNameCriterion
	LanguagePathCriterion
	LanguageShebangCriterion
)
