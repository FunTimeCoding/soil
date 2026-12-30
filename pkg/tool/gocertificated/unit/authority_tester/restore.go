package authority_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
)

func Restore(r *record.Record) *certificate_authority.Authority {
	return certificate_authority.New(r.Material())
}
