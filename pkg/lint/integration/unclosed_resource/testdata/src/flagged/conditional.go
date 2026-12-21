package example

import "testing"

func newConditionalClient(t *testing.T, keep bool) *Client {
	result := newClient()
	t.Cleanup(
		func() {
			if !keep {
				result.Close()
			}
		},
	)

	return result
}

func UseConditionalClient(t *testing.T) {
	conditional := newConditionalClient(t, false)
	conditional.Work()
}
