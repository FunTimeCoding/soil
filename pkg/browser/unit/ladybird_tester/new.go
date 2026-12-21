package ladybird_tester

import "testing"

func New(t *testing.T) *Tester {
	t.Helper()
	result := Unstarted(t)
	result.Client.Start(t.Context())

	return result
}
