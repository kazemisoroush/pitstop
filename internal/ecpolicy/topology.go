package ecpolicy

// Topology counts how many of each failure domain the cluster actually has.
type Topology struct {
	OSDCount  int
	HostCount int
	RackCount int
	ZoneCount int
}

// Count returns how many domains of the given level exist.
func (topology Topology) Count(domain FailureDomain) int {
	switch domain {
	case FailureDomainOSD:
		return topology.OSDCount
	case FailureDomainHost:
		return topology.HostCount
	case FailureDomainRack:
		return topology.RackCount
	case FailureDomainZone:
		return topology.ZoneCount
	default:
		return 0
	}
}
