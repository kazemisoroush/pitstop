package fleet

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/kazemisoroush/pitstop/internal/telemetry"
)

// Fleet is every simulated vehicle, advancing on one shared simulated clock.
type Fleet struct {
	vehicles []*Vehicle
}

// NewFleet builds a reproducible fleet from a seed.
func NewFleet(deviceCount int, randomSeed int64, startedAt time.Time) *Fleet {
	random := rand.New(rand.NewSource(randomSeed))
	vehicles := make([]*Vehicle, 0, deviceCount)

	for index := range deviceCount {
		identifier := fmt.Sprintf("fleet-%04d", index+1)
		vehicles = append(vehicles, NewVehicle(identifier, rand.New(rand.NewSource(random.Int63())), startedAt))
	}

	return &Fleet{vehicles: vehicles}
}

// Vehicles exposes every vehicle so a caller can batch per device.
func (fleet *Fleet) Vehicles() []*Vehicle {
	return fleet.vehicles
}

// Advance steps every vehicle and returns one reading each plus any maintenance that happened.
func (fleet *Fleet) Advance(simulatedElapsed time.Duration) ([]telemetry.Reading, []telemetry.MaintenanceEvent) {
	readings := make([]telemetry.Reading, 0, len(fleet.vehicles))
	events := make([]telemetry.MaintenanceEvent, 0)

	for _, vehicle := range fleet.vehicles {
		reading, vehicleEvents := vehicle.Advance(simulatedElapsed)
		readings = append(readings, reading)
		events = append(events, vehicleEvents...)
	}

	return readings, events
}
