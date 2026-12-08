package layer

type Guard func(
	touched []string,
	changed []string,
) []string
