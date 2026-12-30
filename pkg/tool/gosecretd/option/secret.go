package option

import (
	"github.com/funtimecoding/soil/pkg/openbao/face"
	webFace "github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Secret struct {
	option.Web
	Metric            option.Web
	Source            func() face.OpenbaoClient
	AuthorityMount    string
	AuthorityVerifier func() webFace.TokenVerifier
}
