package name_server

import (
	"github.com/funtimecoding/soil/pkg/network/constant"
	"golang.org/x/net/dns/dnsmessage"
	"net/netip"
	"strings"
)

func answer(query []byte) ([]byte, bool) {
	var p dnsmessage.Parser
	h, e := p.Start(query)

	if e != nil {
		return nil, false
	}

	q, f := p.Question()

	if f != nil {
		return nil, false
	}

	reply := dnsmessage.Message{
		ID:            h.ID,
		Response:      true,
		Authoritative: true,
		Questions:     []dnsmessage.Question{q},
	}
	known := strings.EqualFold(q.Name.String(), constant.FixtureDomainName)

	switch {
	case !known:
		reply.RCode = dnsmessage.RCodeNameError
	case q.Type == dnsmessage.TypeA:
		reply.Answers = append(
			reply.Answers,
			dnsmessage.Resource{
				Header: dnsmessage.ResourceHeader{
					Name:  q.Name,
					Type:  dnsmessage.TypeA,
					Class: dnsmessage.ClassINET,
					TTL:   60,
				},
				Body: &dnsmessage.AResource{
					A: netip.MustParseAddr(constant.FixtureDomainAddress).As4(),
				},
			},
		)
	case q.Type == dnsmessage.TypeTXT:
		reply.Answers = append(
			reply.Answers,
			dnsmessage.Resource{
				Header: dnsmessage.ResourceHeader{
					Name:  q.Name,
					Type:  dnsmessage.TypeTXT,
					Class: dnsmessage.ClassINET,
					TTL:   60,
				},
				Body: &dnsmessage.TXTResource{
					TXT: []string{constant.FixtureDomainText},
				},
			},
		)
	}

	b, g := reply.Pack()

	return b, g == nil
}
