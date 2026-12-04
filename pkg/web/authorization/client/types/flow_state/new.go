package flow_state

func New(
	verifier string,
	state string,
	nonce string,
	returnPath string,
	callbackLocator string,
) *State {
	return &State{
		Verifier:        verifier,
		State:           state,
		Nonce:           nonce,
		ReturnPath:      returnPath,
		CallbackLocator: callbackLocator,
	}
}
