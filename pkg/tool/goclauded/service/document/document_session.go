package document

func documentSession(metadata map[string][]string) string {
	value := metadata["session_id"]

	if len(value) == 0 {
		return ""
	}

	return value[0]
}
