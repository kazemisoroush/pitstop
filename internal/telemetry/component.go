package telemetry

// Component names a serviceable part of a vehicle that the platform predicts failures for.
type Component string

// The components the platform predicts failures for.
const (
	ComponentBearing  Component = "bearing"
	ComponentInjector Component = "injector"
	ComponentBattery  Component = "battery"
)

// AllComponents lists every component the platform models.
func AllComponents() []Component {
	return []Component{ComponentBearing, ComponentInjector, ComponentBattery}
}

// Valid reports whether the component is one the platform models.
func (component Component) Valid() bool {
	switch component {
	case ComponentBearing, ComponentInjector, ComponentBattery:
		return true
	default:
		return false
	}
}

// String renders the component as its wire value.
func (component Component) String() string {
	return string(component)
}
