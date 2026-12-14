package randomness

import "math"

const (
	ReferenceMealPrice = 3.3
	ReducedMealPrice   = 1.0
	PriceElasticity    = -0.25
)

// AdjustedStudentCount scales the baseline student count using N(p) = round(N0 * (p / p0)^elasticity).
func AdjustedStudentCount(baseCount int, mealPrice float64) int {
	if baseCount <= 0 || mealPrice <= 0 {
		return baseCount
	}

	factor := math.Pow(mealPrice/ReferenceMealPrice, PriceElasticity)

	return max(1, int(math.Round(float64(baseCount)*factor)))
}
