package scoring

import "github.com/kazemisoroush/pitstop/internal/telemetry"

// ServiceStatus is the plain language verdict an operator acts on.
type ServiceStatus string

// The verdicts an operator acts on.
const (
	StatusHealthy    ServiceStatus = "healthy"
	StatusWatch      ServiceStatus = "watch"
	StatusServiceNow ServiceStatus = "service_now"
)

const (
	serviceNowThresholdHours = 72
	watchThresholdHours      = 336
)

// ComponentScore is the platform's verdict on one component of one vehicle.
type ComponentScore struct {
	Component                telemetry.Component `json:"component"`
	RemainingUsefulLifeHours float64             `json:"remaining_useful_life_hours"`
	HealthFraction           float64             `json:"health_fraction"`
	Status                   ServiceStatus       `json:"status"`
}

// StatusForRemainingLife maps predicted hours to the verdict an operator acts on.
func StatusForRemainingLife(remainingHours float64) ServiceStatus {
	switch {
	case remainingHours <= serviceNowThresholdHours:
		return StatusServiceNow
	case remainingHours <= watchThresholdHours:
		return StatusWatch
	default:
		return StatusHealthy
	}
}
