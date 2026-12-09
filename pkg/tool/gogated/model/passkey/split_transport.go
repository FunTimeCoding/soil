package passkey

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/go-webauthn/webauthn/protocol"
	"strings"
)

func splitTransport(s string) []protocol.AuthenticatorTransport {
	var result []protocol.AuthenticatorTransport

	if s == "" {
		return result
	}

	for t := range strings.SplitSeq(s, stringsConstant.Comma) {
		result = append(result, protocol.AuthenticatorTransport(t))
	}

	return result
}
