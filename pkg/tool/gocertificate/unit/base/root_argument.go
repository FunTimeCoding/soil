package base

func RootArgument() []string {
	return []string{
		"root",
		"--common-name",
		"Example Root CA",
		"--country",
		"XX",
		"--province",
		"Example Province",
		"--organization",
		"Example",
		"--domain",
		"example.org",
	}
}
