package relayed

func Wrap(e error) *RelayedError {
	return &RelayedError{cause: e}
}
