package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/external/served_chain"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
)

func (s *Service) CheckCertificate(
	x context.Context,
	host string,
	port int,
	serverName string,
	upgrade string,
) (*certificate_check.Check, error) {
	if port < 1 || port > 65535 {
		return nil, validation.New(constant.PortInvalid, port)
	}

	if upgrade != "" &&
		upgrade != constant.UpgradeMail &&
		upgrade != constant.UpgradeDatabase {
		return nil, validation.New(constant.UpgradeUnknown, upgrade)
	}

	if serverName == "" {
		serverName = host
	}

	result := certificate_check.NewCheck(host, port, serverName, upgrade)
	chain, e := served_chain.Read(
		x,
		host,
		port,
		serverName,
		upgrade,
		constant.CheckTimeout,
	)

	if e != nil {
		result.Failure = e.Error()

		return result, nil
	}

	if len(chain) == 0 {
		result.Failure = constant.ChainEmpty

		return result, nil
	}

	now := s.clock()

	for _, c := range chain {
		result.Chain = append(result.Chain, convert.Link(c, now))
	}

	result.PublicVerified, result.PublicFailure = verified(
		chain,
		nil,
		nil,
		serverName,
		now,
	)

	if f := s.verifyInternal(x, result, chain, serverName); f != nil {
		return nil, f
	}

	match, g := s.recordMatch(x, chain[0])

	if g != nil {
		return nil, g
	}

	result.Record = match

	return result, nil
}
