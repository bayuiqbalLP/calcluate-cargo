package cargo

import "math"

// MinVolumeTotalRounded = round(totalPieces * minVolumePerPiece)
func MinVolumeTotalRounded(totalPieces int, minVolumePerPiece float64) float64 {
	if totalPieces <= 0 || minVolumePerPiece <= 0 {
		return 0
	}
	return math.Round(float64(totalPieces) * minVolumePerPiece)
}
