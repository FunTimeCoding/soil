package passkey_tester

import "github.com/funtimecoding/soil/pkg/notation"

func clientNotation(
	ceremony string,
	challenge string,
	origin string,
) []byte {
	return notation.Marshal(
		map[string]any{
			"type":        ceremony,
			"challenge":   challenge,
			"origin":      origin,
			"crossOrigin": false,
		},
	)
}
