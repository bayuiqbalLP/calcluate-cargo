package cargo

// NeedUploadProofPhoto = true only if CW > CW_reweigh and minimum-volume flag is false.
func NeedUploadProofPhoto(cw, cwReweigh float64, isMinimum bool) bool {
	return !isMinimum && cwReweigh > 0 && cw > cwReweigh
}
