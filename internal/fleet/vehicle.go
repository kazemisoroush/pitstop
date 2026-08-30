package fleet

import (
	"math"
	"math/rand"
	"time"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

const (
	depotLatitude            = -33.8688
	depotLongitude           = 151.2093
	routeRadiusDegrees       = 0.35
	earthDegreesPerKilometre = 1.0 / 111.0
)

// Vehicle is one simulated truck with its own wear, route and sensor noise.
type Vehicle struct {
	identifier             string
	random                 *rand.Rand
	wear                   map[telemetry.Component]*ComponentWear
	odometerKilometres     float64
	headingRadians         float64
	speedKilometresPerHour float64
	simulatedClock         time.Time
}

// NewVehicle builds a truck partway through the life of every one of its parts.
func NewVehicle(identifier string, random *rand.Rand, startedAt time.Time) *Vehicle {
	wear := make(map[telemetry.Component]*ComponentWear, len(telemetry.AllComponents()))

	for _, component := range telemetry.AllComponents() {
		lifetime := componentLifetimeHours(component) * (0.7 + 0.6*random.Float64())
		wear[component] = &ComponentWear{
			AgeHours:      lifetime * random.Float64(),
			LifetimeHours: lifetime,
		}
	}

	return &Vehicle{
		identifier:             identifier,
		random:                 random,
		wear:                   wear,
		odometerKilometres:     150_000 + random.Float64()*600_000,
		headingRadians:         random.Float64() * 2 * math.Pi,
		speedKilometresPerHour: 60 + random.Float64()*30,
		simulatedClock:         startedAt,
	}
}

// Identifier is the device identifier this vehicle reports under.
func (vehicle *Vehicle) Identifier() string {
	return vehicle.identifier
}

// Advance moves the vehicle forward by the simulated elapsed time and returns what it reports.
func (vehicle *Vehicle) Advance(simulatedElapsed time.Duration) (telemetry.Reading, []telemetry.MaintenanceEvent) {
	elapsedHours := simulatedElapsed.Hours()
	vehicle.simulatedClock = vehicle.simulatedClock.Add(simulatedElapsed)

	vehicle.updateMotion(elapsedHours)

	for _, wear := range vehicle.wear {
		wear.AgeHours += elapsedHours
	}

	reading := vehicle.report()
	events := vehicle.replaceExpiredComponents()

	return reading, events
}

// RemainingLifeHours reports the true remaining life, which the simulator knows and the model must learn.
func (vehicle *Vehicle) RemainingLifeHours(component telemetry.Component) float64 {
	return vehicle.wear[component].RemainingHours()
}

func (vehicle *Vehicle) updateMotion(elapsedHours float64) {
	vehicle.speedKilometresPerHour = clamp(vehicle.speedKilometresPerHour+vehicle.random.NormFloat64()*4, 0, 105)
	vehicle.headingRadians += vehicle.random.NormFloat64() * 0.05

	travelled := vehicle.speedKilometresPerHour * elapsedHours
	vehicle.odometerKilometres += travelled
}

func (vehicle *Vehicle) report() telemetry.Reading {
	bearing := vehicle.wear[telemetry.ComponentBearing].Fraction()
	injector := vehicle.wear[telemetry.ComponentInjector].Fraction()
	battery := vehicle.wear[telemetry.ComponentBattery].Fraction()

	hourOfDay := float64(vehicle.simulatedClock.UTC().Hour())
	ambient := 18 + 7*math.Sin((hourOfDay-9)/24*2*math.Pi) + vehicle.random.NormFloat64()*0.6

	offsetKilometres := vehicle.odometerKilometres * earthDegreesPerKilometre

	return telemetry.Reading{
		DeviceIdentifier:           vehicle.identifier,
		RecordedAt:                 vehicle.simulatedClock,
		EngineRevolutionsPerMinute: 780 + vehicle.speedKilometresPerHour*17 + injector*140 + vehicle.random.NormFloat64()*35,
		CoolantTemperatureCelsius:  82 + ambient*0.18 + bearing*7 + vehicle.random.NormFloat64()*1.1,
		OilPressureKilopascal:      430 - bearing*95 + vehicle.random.NormFloat64()*7,
		VibrationRootMeanSquare:    0.22 + 2.6*math.Pow(bearing, 2.5) + vehicle.random.NormFloat64()*0.035,
		BatteryVoltage:             14.25 - battery*1.55 + vehicle.random.NormFloat64()*0.05,
		FuelRateLitresPerHour:      21 + vehicle.speedKilometresPerHour*0.12 + injector*9.5 + vehicle.random.NormFloat64()*0.7,
		SpeedKilometresPerHour:     vehicle.speedKilometresPerHour,
		OdometerKilometres:         vehicle.odometerKilometres,
		AmbientTemperatureCelsius:  ambient,
		Latitude:                   clamp(depotLatitude+routeRadiusDegrees*math.Sin(offsetKilometres), -90, 90),
		Longitude:                  clamp(depotLongitude+routeRadiusDegrees*math.Cos(offsetKilometres), -180, 180),
	}
}

func (vehicle *Vehicle) replaceExpiredComponents() []telemetry.MaintenanceEvent {
	events := make([]telemetry.MaintenanceEvent, 0)

	for component, wear := range vehicle.wear {
		if !wear.Expired() {
			continue
		}

		events = append(events, telemetry.MaintenanceEvent{
			DeviceIdentifier:   vehicle.identifier,
			Component:          component,
			Kind:               telemetry.MaintenanceKindFailure,
			OccurredAt:         vehicle.simulatedClock,
			OdometerKilometres: vehicle.odometerKilometres,
		})

		wear.LifetimeHours = componentLifetimeHours(component) * (0.7 + 0.6*vehicle.random.Float64())
		wear.AgeHours = 0
	}

	return events
}

func componentLifetimeHours(component telemetry.Component) float64 {
	switch component {
	case telemetry.ComponentBearing:
		return 5200
	case telemetry.ComponentInjector:
		return 3600
	case telemetry.ComponentBattery:
		return 2400
	default:
		return 3000
	}
}

func clamp(value float64, lowest float64, highest float64) float64 {
	return math.Min(math.Max(value, lowest), highest)
}
