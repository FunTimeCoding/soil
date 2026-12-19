package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	gitlabFace "github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/option"
)

func instanceClientBuilder(
	o *option.Gitlab,
	l *logger.Logger,
	r face.Reporter,
) func(*instance.Instance) (*instance_client.Client[gitlabFace.GitLabClient], error) {
	return func(i *instance.Instance) (*instance_client.Client[gitlabFace.GitLabClient], error) {
		c, e := o.Client(i)

		if e != nil {
			return nil, e
		}

		return instance_client.New(
			c,
			peer.New(
				join.Colon(constant.InstancePeer, i.Name),
				i.Host,
				c,
				l,
				r,
			),
		), nil
	}
}
