package scan

import "slices"

func isSuppressed(
	suppress map[string][]string,
	operationIdentifier string,
	concernKey string,
) bool {
	keys, okay := suppress[operationIdentifier]

	if !okay {
		return false
	}

	return slices.Contains(keys, concernKey)
}
