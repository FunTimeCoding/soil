package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
	"testing"
)

func TestCertificateSummaryKeys(t *testing.T) {
	assert.String(
		t,
		`{"name":"alfa","namespace":"bravo","dns_names":"charlie.example","ready":"True","expires":"in 30 days","expire_time":"2026-02-01T00:00:00Z","renewal":"due"}`,
		string(
			notation.Marshal(
				response.CertificateSummary{
					Name:       "alfa",
					Namespace:  "bravo",
					DnsNames:   "charlie.example",
					Ready:      "True",
					Expires:    "in 30 days",
					ExpireTime: "2026-02-01T00:00:00Z",
					Renewal:    "due",
				},
			),
		),
	)
}
