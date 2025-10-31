package cargo

import "math"

// VolumeWeightFromDimsRounded = round(L*W*H*totalPieces / divider)
func VolumeWeightFromDimsRounded(length, width, height, totalPieces int, divider float64) float64 {
	if length <= 0 || width <= 0 || height <= 0 || totalPieces <= 0 || divider <= 0 {
		return 0
	}
	return math.Round((float64(length) * float64(width) * float64(height) * float64(totalPieces)) / divider)
}

// VolumeWeightFromDimsExact = (L*W*H*totalPieces / divider) (no rounding)
func VolumeWeightFromDimsExact(length, width, height, totalPieces int, divider float64) float64 {
	if length <= 0 || width <= 0 || height <= 0 || totalPieces <= 0 || divider <= 0 {
		return 0
	}
	return (float64(length) * float64(width) * float64(height) * float64(totalPieces)) / divider
}
