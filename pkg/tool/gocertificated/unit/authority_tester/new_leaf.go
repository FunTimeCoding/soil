package authority_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/distinguished_name"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
	"time"
)

func NewLeaf(
	cluster *certificate_authority.Authority,
	common string,
	host []string,
) *material.Material {
	n := distinguished_name.New()
	n.CommonName = common
	r := issue_request.New()
	r.Kind = constant.KindServer
	r.Name = n
	r.Host = host
	r.Start = time.Now()
	r.ValidDay = constant.LeafValidityDay
	result, e := cluster.Issue(r)
	errors.PanicOnError(e)

	return result
}
