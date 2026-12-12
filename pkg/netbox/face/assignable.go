package face

type Assignable interface {
	SetRoles(v []int64)
	SetClusters(v []int64)
	SetPlatforms(v []int64)
	SetSites(v []int64)
	SetTenants(v []int64)
	SetTags(v []string)
}
