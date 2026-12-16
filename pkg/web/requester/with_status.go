package requester

func (r *Requester) WithStatus(
	status int,
	class string,
) *Requester {
	r.table = r.table.Override(status, class)

	return r
}
