package cargo

import "math"

// HeightFromVolumeWeight = floor(VW * divider / (L*W*totalPieces))
func HeightFromVolumeWeight(vw float64, length, width, totalPieces int, divider float64) int {
	if vw <= 0 || length <= 0 || width <= 0 || totalPieces <= 0 || divider <= 0 {
		return 0
	}
	return int(math.Floor((vw * divider) / (float64(length) * float64(width) * float64(totalPieces))))
}
