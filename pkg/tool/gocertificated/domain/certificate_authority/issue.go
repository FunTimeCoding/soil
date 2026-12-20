package certificate_authority

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/issue_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
)

func (a *Authority) Issue(
	r *issue_request.Request,
) (*material.Material, error) {
	k := newKey()
	c, e := a.Sign(r, k.Public())

	if e != nil {
		return nil, e
	}

	return material.New(c, k), nil
}
