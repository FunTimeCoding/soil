package issued_gauge

import "context"

func (g *Gauge) tick(context.Context) []error {
	live, e := g.live()

	if e != nil {
		return []error{e}
	}

	g.expiry.Reset()

	for _, r := range live {
		g.expiry.WithLabelValues(
			r.Serial,
			r.CommonName,
			r.Issuer,
			r.Kind,
		).Set(float64(r.End.Unix()))
	}

	return nil
}
