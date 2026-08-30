package ecpolicy_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/ecpolicy"
)

func codes(findings []ecpolicy.Finding) []string {
	collected := make([]string, 0, len(findings))
	for _, finding := range findings {
		collected = append(collected, finding.Code)
	}

	return collected
}

func TestValidateRejectsAProfileThatCannotBePlaced(t *testing.T) {
	// Arrange
	validator := ecpolicy.NewValidator(ecpolicy.Topology{HostCount: 8})
	pool := ecpolicy.Pool{Name: "telemetry-shards", FailureDomain: ecpolicy.FailureDomainHost, DataChunks: 8, CodingChunks: 4}

	// Act
	findings := validator.Validate([]ecpolicy.Pool{pool})

	// Assert
	require.NotEmpty(t, findings)
	assert.Equal(t, ecpolicy.SeverityError, findings[0].Severity)
	assert.Contains(t, codes(findings), "cannot_place")
	assert.Contains(t, findings[0].Message, "creating+incomplete")
}

func TestValidateRejectsAProfileWithNoRoomToRecover(t *testing.T) {
	// Arrange
	validator := ecpolicy.NewValidator(ecpolicy.Topology{HostCount: 6})
	pool := ecpolicy.Pool{Name: "telemetry-shards", FailureDomain: ecpolicy.FailureDomainHost, DataChunks: 4, CodingChunks: 2}

	// Act
	findings := validator.Validate([]ecpolicy.Pool{pool})

	// Assert
	assert.Contains(t, codes(findings), "no_recovery_headroom")
}

func TestValidateWarnsWhenMaintenanceWouldDegradeThePool(t *testing.T) {
	// Arrange
	validator := ecpolicy.NewValidator(ecpolicy.Topology{HostCount: 7})
	pool := ecpolicy.Pool{Name: "telemetry-shards", FailureDomain: ecpolicy.FailureDomainHost, DataChunks: 4, CodingChunks: 2}

	// Act
	findings := validator.Validate([]ecpolicy.Pool{pool})

	// Assert
	require.Len(t, findings, 1)
	assert.Equal(t, ecpolicy.SeverityWarning, findings[0].Severity)
	assert.Equal(t, "no_maintenance_headroom", findings[0].Code)
}

func TestValidateAcceptsAProfileWithMaintenanceHeadroom(t *testing.T) {
	// Arrange
	validator := ecpolicy.NewValidator(ecpolicy.Topology{HostCount: 8})
	pool := ecpolicy.Pool{Name: "telemetry-shards", FailureDomain: ecpolicy.FailureDomainHost, DataChunks: 4, CodingChunks: 2}

	// Act
	findings := validator.Validate([]ecpolicy.Pool{pool})

	// Assert
	assert.Empty(t, findings)
}

func TestValidateRejectsErasureCodingWithNoParity(t *testing.T) {
	// Arrange
	validator := ecpolicy.NewValidator(ecpolicy.Topology{HostCount: 12})
	pool := ecpolicy.Pool{Name: "telemetry-shards", FailureDomain: ecpolicy.FailureDomainHost, DataChunks: 4}

	// Act
	findings := validator.Validate([]ecpolicy.Pool{pool})

	// Assert
	assert.Contains(t, codes(findings), "invalid_coding_chunks")
}

func TestValidateWarnsAboutTwoWayReplication(t *testing.T) {
	// Arrange
	validator := ecpolicy.NewValidator(ecpolicy.Topology{HostCount: 12})
	pool := ecpolicy.Pool{Name: "raw-landing", FailureDomain: ecpolicy.FailureDomainHost, ReplicaSize: 2}

	// Act
	findings := validator.Validate([]ecpolicy.Pool{pool})

	// Assert
	assert.Contains(t, codes(findings), "two_way_replication")
}

func TestValidateRejectsAFailureDomainTheClusterDoesNotDeclare(t *testing.T) {
	// Arrange
	validator := ecpolicy.NewValidator(ecpolicy.Topology{HostCount: 12})
	pool := ecpolicy.Pool{Name: "telemetry-shards", FailureDomain: ecpolicy.FailureDomainRack, DataChunks: 4, CodingChunks: 2}

	// Act
	findings := validator.Validate([]ecpolicy.Pool{pool})

	// Assert
	assert.Contains(t, codes(findings), "topology_unknown")
}

func TestValidateWarnsAboutWideStripes(t *testing.T) {
	// Arrange
	validator := ecpolicy.NewValidator(ecpolicy.Topology{HostCount: 40})
	pool := ecpolicy.Pool{Name: "archive", FailureDomain: ecpolicy.FailureDomainHost, DataChunks: 17, CodingChunks: 3}

	// Act
	findings := validator.Validate([]ecpolicy.Pool{pool})

	// Assert
	assert.Contains(t, codes(findings), "wide_stripe")
}

func TestPoolRawOverheadMatchesTheSchemeItDeclares(t *testing.T) {
	// Arrange
	erasure := ecpolicy.Pool{DataChunks: 4, CodingChunks: 2}
	replicated := ecpolicy.Pool{ReplicaSize: 3}

	// Act
	erasureOverhead := erasure.RawOverhead()
	replicatedOverhead := replicated.RawOverhead()

	// Assert
	assert.InDelta(t, 1.5, erasureOverhead, 0.0001)
	assert.InDelta(t, 3.0, replicatedOverhead, 0.0001)
	assert.Equal(t, 2, erasure.SurvivableLosses())
	assert.Equal(t, 2, replicated.SurvivableLosses())
}
