package stored_request

import (
	"authelia.com/provider/oauth2"
	"strings"
)

func unmarshalArguments(s string) oauth2.Arguments {
	if s == "" {
		return oauth2.Arguments{}
	}

	return strings.Split(s, " ")
}
