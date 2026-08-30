package ecpolicy

import "fmt"

const (
	recoveryHeadroomDomains    = 1
	maintenanceHeadroomDomains = 2
	wideStripeChunkCount       = 16
)

// Validator checks declared pools against the cluster they will be created on.
type Validator struct {
	topology Topology
}

// NewValidator builds the guardrail for one cluster topology.
func NewValidator(topology Topology) *Validator {
	return &Validator{topology: topology}
}

// Validate returns every objection to every pool, errors first.
func (validator *Validator) Validate(pools []Pool) []Finding {
	findings := make([]Finding, 0)

	for _, pool := range pools {
		findings = append(findings, validator.validatePool(pool)...)
	}

	errorsFirst := make([]Finding, 0, len(findings))
	for _, finding := range findings {
		if finding.Severity == SeverityError {
			errorsFirst = append(errorsFirst, finding)
		}
	}

	for _, finding := range findings {
		if finding.Severity != SeverityError {
			errorsFirst = append(errorsFirst, finding)
		}
	}

	return errorsFirst
}

func (validator *Validator) validatePool(pool Pool) []Finding {
	findings := make([]Finding, 0)

	if !pool.FailureDomain.Valid() {
		return append(findings, finding(SeverityError, pool, "unknown_failure_domain",
			fmt.Sprintf("failure domain %q is not a CRUSH bucket type", pool.FailureDomain)))
	}

	if pool.Erasure() {
		findings = append(findings, validator.validateErasureShape(pool)...)
	} else if pool.ReplicaSize < 1 {
		findings = append(findings, finding(SeverityError, pool, "invalid_replica_size",
			fmt.Sprintf("replica size %d must be at least one", pool.ReplicaSize)))
	}

	available := validator.topology.Count(pool.FailureDomain)
	required := pool.RequiredDomains()

	switch {
	case available == 0:
		findings = append(findings, finding(SeverityError, pool, "topology_unknown",
			fmt.Sprintf("the cluster declares no %s to place across", pool.FailureDomain)))

	case available < required:
		findings = append(findings, finding(SeverityError, pool, "cannot_place",
			fmt.Sprintf("needs %d %s but the cluster has %d, so every placement group stays creating+incomplete",
				required, pool.FailureDomain, available)))

	case available < required+recoveryHeadroomDomains:
		findings = append(findings, finding(SeverityError, pool, "no_recovery_headroom",
			fmt.Sprintf("needs %d %s and the cluster has exactly %d, so losing one leaves no target to recover onto",
				required, pool.FailureDomain, available)))

	case available < required+maintenanceHeadroomDomains:
		findings = append(findings, finding(SeverityWarning, pool, "no_maintenance_headroom",
			fmt.Sprintf("needs %d %s and the cluster has %d, so the pool degrades whenever one is taken out for maintenance",
				required, pool.FailureDomain, available)))
	}

	if pool.Erasure() && pool.DataChunks+pool.CodingChunks > wideStripeChunkCount {
		findings = append(findings, finding(SeverityWarning, pool, "wide_stripe",
			fmt.Sprintf("a %d+%d stripe reads %d chunks to rebuild one, which is a lot of recovery traffic on a shared fabric",
				pool.DataChunks, pool.CodingChunks, pool.DataChunks)))
	}

	if !pool.Erasure() && pool.ReplicaSize == 2 {
		findings = append(findings, finding(SeverityWarning, pool, "two_way_replication",
			"two copies cannot tell which one is right when they disagree, so a third copy or erasure coding is safer"))
	}

	return findings
}

func (validator *Validator) validateErasureShape(pool Pool) []Finding {
	findings := make([]Finding, 0)

	if pool.DataChunks < 1 {
		findings = append(findings, finding(SeverityError, pool, "invalid_data_chunks",
			fmt.Sprintf("dataChunks %d must be at least one", pool.DataChunks)))
	}

	if pool.CodingChunks < 1 {
		findings = append(findings, finding(SeverityError, pool, "invalid_coding_chunks",
			fmt.Sprintf("codingChunks %d must be at least one, or the pool cannot survive any loss", pool.CodingChunks)))
	}

	return findings
}

func finding(severity Severity, pool Pool, code string, message string) Finding {
	return Finding{Severity: severity, Pool: pool.Name, File: pool.SourceFile, Code: code, Message: message}
}
