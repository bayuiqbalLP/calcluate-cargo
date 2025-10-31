package cargo

import "math"

// ChargeableWeight = max(GrossWeight, VolumeWeight)
func ChargeableWeight(gw, vw float64) float64 {
	return math.Max(gw, vw)
}
