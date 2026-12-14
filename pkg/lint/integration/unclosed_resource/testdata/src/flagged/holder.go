package example

type Holder struct {
	client *Client
}

func newHolder() *Holder {
	return &Holder{client: newClient()}
}

func (h *Holder) Client() *Client {
	return h.client
}

func (h *Holder) Close() {
	h.client.Close()
}

func clientFromOwnedHolder() *Client {
	owned := newHolder()

	return owned.Client()
}

func clientFromAny() *Client {
	var v any = newClient()

	return v.(*Client)
}

func UseClientFromAny() {
	fromAny := clientFromAny()
	fromAny.Work()
}

func clientFromSlice() *Client {
	clients := []*Client{newClient()}

	return clients[0]
}

func UseClientFromSlice() {
	fromSlice := clientFromSlice()
	fromSlice.Work()
}
