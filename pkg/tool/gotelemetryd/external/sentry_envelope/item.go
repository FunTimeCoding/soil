package sentry_envelope

type item struct {
	Type   string `json:"type"`
	Length *int   `json:"length"`
}
