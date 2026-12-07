package access_token

func (v *Verifier) Close() {
	v.pool.Close()
}
