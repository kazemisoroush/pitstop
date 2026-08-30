package ecpolicy

// FailureDomain is the level of the CRUSH tree that copies or chunks must be spread across.
type FailureDomain string

// The CRUSH bucket types a pool can be spread across.
const (
	FailureDomainOSD  FailureDomain = "osd"
	FailureDomainHost FailureDomain = "host"
	FailureDomainRack FailureDomain = "rack"
	FailureDomainZone FailureDomain = "zone"
)

// Valid reports whether the failure domain is one Ceph places against.
func (domain FailureDomain) Valid() bool {
	switch domain {
	case FailureDomainOSD, FailureDomainHost, FailureDomainRack, FailureDomainZone:
		return true
	default:
		return false
	}
}

// String renders the failure domain as its CRUSH bucket type.
func (domain FailureDomain) String() string {
	return string(domain)
}
