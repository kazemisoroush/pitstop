package fleet

import "math"

// ComponentWear tracks how far through its life one part of one vehicle is.
type ComponentWear struct {
	AgeHours      float64
	LifetimeHours float64
}

// Fraction is how much of the part's life has been used, from zero to one.
func (wear ComponentWear) Fraction() float64 {
	if wear.LifetimeHours <= 0 {
		return 1
	}

	return math.Min(wear.AgeHours/wear.LifetimeHours, 1)
}

// RemainingHours is how long the part has left before it fails.
func (wear ComponentWear) RemainingHours() float64 {
	return math.Max(wear.LifetimeHours-wear.AgeHours, 0)
}

// Expired reports whether the part has reached the end of its life.
func (wear ComponentWear) Expired() bool {
	return wear.AgeHours >= wear.LifetimeHours
}
