package request

func NewPreload(
	declaration string,
	channel string,
) *Preload {
	return &Preload{
		Declaration: declaration,
		Arguments:   []*Channel{NewChannel(channel)},
	}
}
