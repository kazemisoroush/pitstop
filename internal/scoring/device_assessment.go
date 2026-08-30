package scoring

import "time"

// DeviceAssessment is the full verdict for one vehicle at one moment.
type DeviceAssessment struct {
	DeviceIdentifier string           `json:"device_identifier"`
	ModelVersion     string           `json:"model_version"`
	AssessedAt       time.Time        `json:"assessed_at"`
	WindowReadings   int              `json:"window_readings"`
	Components       []ComponentScore `json:"components"`
}

// WorstStatus returns the verdict an operator should act on first.
func (assessment DeviceAssessment) WorstStatus() ServiceStatus {
	worst := StatusHealthy

	for _, component := range assessment.Components {
		switch component.Status {
		case StatusServiceNow:
			return StatusServiceNow
		case StatusWatch:
			worst = StatusWatch
		case StatusHealthy:
		}
	}

	return worst
}
