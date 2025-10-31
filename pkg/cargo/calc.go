package cargo

import "math"

// CalculateInit — used for INIT / ADD_STT / REMOVE_STT.
func CalculateInit(in Input) Result {
	in = WithDefaults(in)

	minVW := MinVolumeTotalRounded(in.TotalPieces, in.MinVolumePerPiece)

	startVW := in.VolumeWeightReweigh
	if in.IsMinimumVolumePerPiece {
		startVW = minVW
	}

	height := HeightFromVolumeWeight(startVW, in.Length, in.Width, in.TotalPieces, in.Divider)

	vwExact := VolumeWeightFromDimsExact(in.Length, in.Width, height, in.TotalPieces, in.Divider)
	var vw float64
	if vwExact < minVW {
		height++
		vw = VolumeWeightFromDimsRounded(in.Length, in.Width, height, in.TotalPieces, in.Divider)
	} else {
		vw = vwExact
	}

	cw := ChargeableWeight(in.CurrentGrossWeight, vw)
	return Result{
		Height:             height,
		VolumeWeight:       vw,
		ChargeableWeight:   cw,
		IsUploadProofPhoto: false,
	}
}

// CalculateChangeGrossWeightOrPieces — triggered when gross weight or total pieces change.
func CalculateChangeGrossWeightOrPieces(in Input) Result {
	in = WithDefaults(in)
	if in.TotalPieces <= 0 || in.Length <= 0 || in.Width <= 0 || in.Divider <= 0 {
		return Result{}
	}
	minVW := MinVolumeTotalRounded(in.TotalPieces, in.MinVolumePerPiece)

	var vwCandidate float64
	if in.IsMinimumVolumePerPiece {
		vwCandidate = math.Round(math.Max(in.GrossWeight, minVW))
	} else {
		vwCandidate = math.Round(in.GrossWeight)
	}

	height := HeightFromVolumeWeight(vwCandidate, in.Length, in.Width, in.TotalPieces, in.Divider)
	vw := VolumeWeightFromDimsRounded(in.Length, in.Width, height, in.TotalPieces, in.Divider)

	if vw < minVW {
		height++
		vw = VolumeWeightFromDimsRounded(in.Length, in.Width, height, in.TotalPieces, in.Divider)
	}

	cw := ChargeableWeight(in.GrossWeight, vw)
	return Result{
		Height:             height,
		VolumeWeight:       vw,
		ChargeableWeight:   cw,
		IsUploadProofPhoto: NeedUploadProofPhoto(cw, in.ChargeableWeightReweigh, in.IsMinimumVolumePerPiece),
	}
}

// CalculateChangeDimension — triggered when dimension (L/W/H) changes.
func CalculateChangeDimension(in Input) Result {
	in = WithDefaults(in)
	vw := VolumeWeightFromDimsRounded(in.Length, in.Width, in.Height, in.TotalPieces, in.Divider)
	cw := ChargeableWeight(in.GrossWeight, vw)
	return Result{
		Height:             in.Height,
		VolumeWeight:       vw,
		ChargeableWeight:   cw,
		IsUploadProofPhoto: NeedUploadProofPhoto(cw, in.ChargeableWeightReweigh, in.IsMinimumVolumePerPiece),
	}
}

// CalculateByModa - triggered when calculating by moda.
func CalculateChangeModa(in Input) Result {
	if in.IsMinimumVolumePerPiece {
		return CalculateChangeGrossWeightOrPieces(in)
	} else {

		return CalculateChangeDimension(in)
	}
}
