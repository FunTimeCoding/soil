package authority_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
)

func VerifyDirect(
	root *certificate_authority.Authority,
	host string,
) error {
	return Verify(
		root,
		root,
		NewLeaf(root, constant.FixtureImpostor, []string{host}).Certificate,
	)
}
