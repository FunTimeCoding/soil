package absent

func New(cause error) *Absent {
	return &Absent{cause: cause}
}
