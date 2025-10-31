package cargo

const (
	DefaultDivider           = 5000.0
	DefaultMinVolumePerPiece = 10.0
)

type Input struct {
	GrossWeight float64 `json:"gross_weight"`
	TotalPieces int     `json:"total_pieces"`
	Length      int     `json:"length"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`

	Divider                 float64 `json:"divider"`
	MinVolumePerPiece       float64 `json:"min_volume_per_piece"`
	ChargeableWeightReweigh float64 `json:"chargeable_weight_reweigh"`
	IsMinimumVolumePerPiece bool    `json:"is_minimum_volume_per_piece"`

	// Reweigh baseline for INIT
	VolumeWeightReweigh float64 `json:"volume_weight_reweigh"`
	CurrentGrossWeight  float64 `json:"current_gross_weight"`
}

type Result struct {
	Height             int     `json:"height"`
	VolumeWeight       float64 `json:"volume_weight"`
	ChargeableWeight   float64 `json:"chargeable_weight"`
	IsUploadProofPhoto bool    `json:"is_upload_proof_photo"`
}

func WithDefaults(in Input) Input {
	if in.Divider <= 0 {
		in.Divider = DefaultDivider
	}
	if in.MinVolumePerPiece <= 0 {
		in.MinVolumePerPiece = DefaultMinVolumePerPiece
	}
	return in
}
