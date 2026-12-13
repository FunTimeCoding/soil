package overview

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"slices"
)

func sortSilences(v []*silence.Silence) {
	slices.SortStableFunc(
		v,
		func(a, b *silence.Silence) int {
			return silenceEnd(a).Compare(silenceEnd(b))
		},
	)
}
