package authority_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
)

func Armor(a *certificate_authority.Authority) string {
	return string(text_armor.MarshalCertificate(a.Material().Certificate))
}
