package unit

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"testing"
)

func TestListCertificatesToolSeparatesRevokedFromUnrevoked(t *testing.T) {
	s := base.New(t)
	s.CreateRoot()
	s.CreateCluster()
	c := s.Tools()
	issue := map[string]any{
		constant.AuthorityParameter:  constant.FixtureClusterAuthority,
		constant.KindParameter:       string(constant.KindServer),
		constant.CommonNameParameter: constant.FixtureCommonName,
		constant.HostParameter:       []any{constant.FixtureHost},
	}
	var first server.CertificateResponse
	assert.FatalOnError(
		t,
		json.Unmarshal(
			[]byte(c.MustCallTool(constant.IssueCertificate, issue)),
			&first,
		),
	)
	c.MustCallTool(constant.IssueCertificate, issue)
	c.MustCallTool(
		constant.RevokeCertificate,
		map[string]any{constant.SerialParameter: first.Serial},
	)
	kind := string(constant.KindServer)
	var all []server.CertificateResponse
	assert.FatalOnError(
		t,
		json.Unmarshal(
			[]byte(
				c.MustCallTool(
					constant.ListCertificates,
					map[string]any{constant.KindParameter: kind},
				),
			),
			&all,
		),
	)
	assert.Count(t, 2, all)
	var revoked []server.CertificateResponse
	assert.FatalOnError(
		t,
		json.Unmarshal(
			[]byte(
				c.MustCallTool(
					constant.ListCertificates,
					map[string]any{
						constant.KindParameter:    kind,
						constant.RevokedParameter: true,
					},
				),
			),
			&revoked,
		),
	)
	assert.Count(t, 1, revoked)
	assert.String(t, first.Serial, revoked[0].Serial)
	var unrevoked []server.CertificateResponse
	assert.FatalOnError(
		t,
		json.Unmarshal(
			[]byte(
				c.MustCallTool(
					constant.ListCertificates,
					map[string]any{
						constant.KindParameter:    kind,
						constant.RevokedParameter: false,
					},
				),
			),
			&unrevoked,
		),
	)
	assert.Count(t, 1, unrevoked)
}
