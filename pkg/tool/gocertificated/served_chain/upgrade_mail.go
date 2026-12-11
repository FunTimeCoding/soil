package served_chain

import (
	"bufio"
	"errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"io"
	"net"
	"strings"
)

func upgradeMail(c net.Conn) error {
	r := bufio.NewReader(c)

	if _, e := mailReply(r, constant.MailReady); e != nil {
		return e
	}

	if _, e := io.WriteString(c, constant.MailGreeting); e != nil {
		return e
	}

	lines, e := mailReply(r, constant.MailAccepted)

	if e != nil {
		return e
	}

	offered := false

	for _, l := range lines {
		if strings.EqualFold(strings.TrimSpace(l[4:]), constant.MailOffer) {
			offered = true
		}
	}

	if !offered {
		return errors.New(constant.MailWithoutOffer)
	}

	if _, f := io.WriteString(c, constant.MailUpgrade); f != nil {
		return f
	}

	_, g := mailReply(r, constant.MailReady)

	return g
}
