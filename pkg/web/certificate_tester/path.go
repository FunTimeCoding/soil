package certificate_tester

import (
	"encoding/pem"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func (c *Certificate) Path() string {
	c.t.Helper()
	result := filepath.Join(c.t.TempDir(), "trust")
	system.SaveFile(
		result,
		string(
			pem.EncodeToMemory(
				&pem.Block{Type: "CERTIFICATE", Bytes: c.pair.Certificate[0]},
			),
		),
	)

	return result
}
