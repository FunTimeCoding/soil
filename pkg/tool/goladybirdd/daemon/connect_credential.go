package daemon

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/option"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/worker/reply_consumer"
)

func (d *Daemon) connectCredential(
	o *option.Ladybird,
	secret string,
	queue <-chan *message.Reply,
	l *logger.Logger,
	r face.Reporter,
) {
	k := o.Credential()
	h := peer.New(constant.CredentialPeer, k.Address(), k, l, r)
	d.browser.WithCredential(k, h, secret)
	d.credential = k
	d.credentialGuard = h
	d.messages = reply_consumer.New(queue, d.browser.Credential, l, r)
}
