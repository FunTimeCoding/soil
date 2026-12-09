package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/go-webauthn/webauthn/protocol"
	"net/http"
)

func passkeyMediation(r *http.Request) protocol.CredentialMediationRequirement {
	if r.URL.Query().Get(constant.MediationParameter) ==
		string(protocol.MediationConditional) {
		return protocol.MediationConditional
	}

	return protocol.MediationDefault
}
