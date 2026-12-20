package certificate_authority

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/issuance_policy"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
	"time"
)

func NewRoot(
	name *distinguished_name.Name,
	year int,
	start time.Time,
) (*Authority, error) {
	if e := issuance_policy.New(constant.KindRoot).Validate(name); e != nil {
		return nil, e
	}

	r := issue_request.New()
	r.Kind = constant.KindRoot
	r.Name = name
	r.Start = start
	r.ValidYear = year
	t := newTemplate(r)
	k := newKey()

	return New(material.New(newCertificate(t, t, k.Public(), k), k)), nil
}
