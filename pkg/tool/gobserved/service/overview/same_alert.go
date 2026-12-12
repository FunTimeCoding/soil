package overview

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"slices"
)

func sameAlert(
	a *alert.Alert,
	b *alert.Alert,
) bool {
	return a.Fingerprint == b.Fingerprint &&
		a.State == b.State &&
		slices.Equal(a.SilencedBy(), b.SilencedBy()) &&
		slices.Equal(a.InhibitedBy(), b.InhibitedBy())
}
