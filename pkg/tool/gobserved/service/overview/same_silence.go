package overview

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"

func sameSilence(
	a *silence.Silence,
	b *silence.Silence,
) bool {
	return a.Identifier == b.Identifier && a.Matching == b.Matching &&
		a.State == b.State && equalTime(a.End, b.End)
}
