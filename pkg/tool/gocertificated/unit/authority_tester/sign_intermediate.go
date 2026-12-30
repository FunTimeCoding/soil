package authority_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"time"
)

func SignIntermediate(
	root *certificate_authority.Authority,
	request string,
	change func(*issue_request.Request),
) string {
	q, e := text_armor.DecodeSigningRequest([]byte(request))
	errors.Panic(e)
	r := issue_request.New()
	r.Kind = constant.KindIntermediate
	r.Name = distinguished_name.New()
	r.Name.CommonName = q.Subject.CommonName
	r.Constraint = NewDomainConstraint()
	r.Start = time.Now()
	r.ValidYear = constant.IntermediateValidityYear

	if change != nil {
		change(r)
	}

	c, f := root.Sign(r, q.PublicKey)
	errors.Panic(f)

	return string(text_armor.MarshalCertificate(c))
}
