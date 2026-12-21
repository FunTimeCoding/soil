package terraform_plan

func (x *hostIndex) existing(address string) []string {
	if _, okay := x.resources[address]; !okay {
		return nil
	}

	return []string{address}
}
