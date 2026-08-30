package ecpolicy

import "fmt"

// Severity separates a finding that must block a deploy from one worth reading.
type Severity string

// The severities a finding can carry.
const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Finding is one thing the validator objects to about one pool.
type Finding struct {
	Severity Severity
	Pool     string
	File     string
	Code     string
	Message  string
}

// String renders the finding as one line for a terminal or a CI log.
func (finding Finding) String() string {
	return fmt.Sprintf("%s  %s  %s: %s (%s)", finding.Severity, finding.Pool, finding.Code, finding.Message, finding.File)
}
