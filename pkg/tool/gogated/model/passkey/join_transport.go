package passkey

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/go-webauthn/webauthn/protocol"
	"strings"
)

func joinTransport(v []protocol.AuthenticatorTransport) string {
	var result []string

	for _, t := range v {
		result = append(result, string(t))
	}

	return strings.Join(result, stringsConstant.Comma)
}
