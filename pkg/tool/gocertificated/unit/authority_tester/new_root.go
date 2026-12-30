package authority_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"time"
)

func NewRoot() *certificate_authority.Authority {
	result, e := certificate_authority.NewRoot(
		NewRootName(),
		nil,
		constant.RootValidityYear,
		time.Now(),
	)
	errors.Panic(e)

	return result
}
