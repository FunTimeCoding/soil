package unused

type Kind int

func (k Kind) Name() string {
	return ""
}

func (k *Kind) Set() {}

func Orphan() {}
