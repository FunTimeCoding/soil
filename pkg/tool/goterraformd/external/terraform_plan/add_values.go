package terraform_plan

func (x *hostIndex) addValues(m *ValueModule) {
	if m == nil {
		return
	}

	for _, r := range m.Resources {
		a := configurationAddress(r.Address)
		x.values[a] = append(x.values[a], r.Values)
	}

	for _, c := range m.ChildModules {
		x.addValues(c)
	}
}
