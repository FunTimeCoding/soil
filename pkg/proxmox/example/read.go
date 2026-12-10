package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/proxmox"
)

func Read() {
	p := proxmox.NewEnvironment()
	x := context.Background()
	defer p.Close()
	console.Format("Version: %+v\n", p.MustVersion(x))
	console.Format("Cluster: %+v\n", p.MustCluster(x))

	for _, n := range p.MustNodes(x) {
		console.Format("Node list: %+v\n", n)
		o := p.MustNode(x, n.Node)
		console.Format("Node: %+v\n", o)

		for _, m := range p.MustMachines(x, o) {
			console.Format("  Machine list: %+v\n", m)
			console.Format("  Machine: %+v\n", p.MustMachine(x, o, int(m.VMID)))
		}

		for _, c := range p.MustContainers(x, o) {
			console.Format("  Container list: %+v\n", c)
			console.Format(
				"  Container: %+v\n",
				p.MustContainer(x, o, int(c.VMID)),
			)
		}
	}

	for _, d := range p.MustDomains(x) {
		console.Format("Domain list: %+v\n", d)
		console.Format("Domain: %+v\n", p.MustDomain(x, d.Realm))
	}

	for _, g := range p.MustGroups(x) {
		console.Format("Group list: %+v\n", g)
		console.Format("Group: %+v\n", p.MustGroup(x, g.GroupID))
	}

	for _, o := range p.MustPools(x) {
		console.Format("Pool list: %+v\n", o)
		console.Format("Pool: %+v\n", p.MustPool(x, o.PoolID))
	}

	for _, r := range p.MustRoles(x) {
		console.Format("Role list: %+v\n", r)
		console.Format("Role: %+v\n", p.MustRole(x, r.RoleID))
	}

	for _, u := range p.MustUsers(x) {
		console.Format("User list: %+v\n", u)
		console.Format("User: %+v\n", p.MustUser(x, u.UserID))
	}
}
