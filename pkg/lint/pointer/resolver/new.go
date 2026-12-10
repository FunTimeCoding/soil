package resolver

func New() *Resolver {
	return &Resolver{
		Exists:        absent,
		SiblingExists: absent,
		Ignored:       absent,
		Stdlib:        absent,
		Dependency:    absent,
		PrefixExists:  absentPair,
		Literal:       absentPair,
		Routes:        noRoutes,
		Headings:      noHeadings,
		Declares:      declaresAnything,
		DeclaresType:  declaresAnything,
		Tests:         present,
		TestElsewhere: absentPair,
	}
}
