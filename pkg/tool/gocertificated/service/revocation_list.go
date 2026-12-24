package service

import (
	"context"
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_filter"
	"math/big"
)

func (s *Service) RevocationList(x context.Context, name string) ([]byte, error) {
	a, e := s.signingAuthority(x, name)

	if e != nil {
		return nil, e
	}

	revoked, g := s.store.Certificates(
		x,
		certificate_filter.New().Authority(name).Revoked(true),
	)

	if g != nil {
		return nil, g
	}

	var entry []x509.RevocationListEntry

	for _, r := range revoked {
		serial, okay := new(big.Int).SetString(r.Serial, constant.SerialBase)

		if !okay {
			return nil, errors.Format("serial is not a number", r.Serial)
		}

		entry = append(
			entry,
			x509.RevocationListEntry{
				SerialNumber:   serial,
				RevocationTime: *r.Revoked,
			},
		)
	}

	return a.RevocationList(entry, s.clock()), nil
}
