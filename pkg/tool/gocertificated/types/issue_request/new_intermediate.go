package issue_request

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/name_constraint"
	"time"
)

func NewIntermediate(
	commonName string,
	constraint *name_constraint.Constraint,
	permittedKind []string,
	validYear int,
	start time.Time,
) *Request {
	result := New()
	result.Kind = constant.KindIntermediate
	result.Name = distinguished_name.New()
	result.Name.CommonName = commonName
	result.Constraint = constraint
	result.ValidYear = validYear
	result.Start = start

	for _, k := range permittedKind {
		result.PermittedKind = append(
			result.PermittedKind,
			constant.CertificateKind(k),
		)
	}

	return result
}
