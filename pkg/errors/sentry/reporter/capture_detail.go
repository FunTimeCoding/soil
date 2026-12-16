package reporter

import "github.com/getsentry/sentry-go"

func (r *Reporter) CaptureDetail(
	e error,
	key string,
	detail map[string]any,
) string {
	if r.echo {
		r.print(e, key, detail)
	}

	if r.hub == nil {
		return ""
	}

	var identifier string
	r.hub.WithScope(
		func(s *sentry.Scope) {
			s.SetContext(key, detail)
			result := r.hub.CaptureException(e)

			if result != nil {
				identifier = string(*result)
			}
		},
	)

	return identifier
}
